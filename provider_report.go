package main

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

type usageIngestionDiagnostics struct {
	writeFailures     atomic.Uint64
	effectFailures    atomic.Uint64
	lastWriteFailure  atomic.Int64
	lastEffectFailure atomic.Int64
}

type usageIngestionStatus struct {
	WriteFailures       uint64 `json:"write_failures"`
	StateUpdateFailures uint64 `json:"state_update_failures"`
	LastWriteFailureAt  int64  `json:"last_write_failure_at,omitempty"`
	LastStateFailureAt  int64  `json:"last_state_failure_at,omitempty"`
}

func (diagnostics *usageIngestionDiagnostics) status() usageIngestionStatus {
	return usageIngestionStatus{
		WriteFailures: diagnostics.writeFailures.Load(), StateUpdateFailures: diagnostics.effectFailures.Load(),
		LastWriteFailureAt: diagnostics.lastWriteFailure.Load(), LastStateFailureAt: diagnostics.lastEffectFailure.Load(),
	}
}

type providerBudgetConfig struct {
	Budgets map[string]float64 `yaml:"provider_budgets_usd"`
	Invalid bool               `yaml:"-"`
}

var sharedProviderBudgets atomic.Pointer[providerBudgetConfig]

func parseProviderBudgets(raw []byte) providerBudgetConfig {
	var config providerBudgetConfig
	if err := yaml.Unmarshal(raw, &config); err != nil {
		return providerBudgetConfig{Invalid: true}
	}
	for name, amount := range config.Budgets {
		if strings.TrimSpace(name) != name || name == "" || !validProviderBudget(amount) {
			return providerBudgetConfig{Invalid: true}
		}
	}
	var fields map[string]yaml.Node
	if err := yaml.Unmarshal(raw, &fields); err != nil {
		return providerBudgetConfig{Invalid: true}
	}
	if config.Budgets == nil {
		config.Budgets = make(map[string]float64)
	}
	for key, node := range fields {
		name, ok := strings.CutPrefix(key, "provider_budget_usd.")
		if !ok {
			continue
		}
		var amount float64
		if name == "" || node.Decode(&amount) != nil || (amount != 0 && !validProviderBudget(amount)) {
			return providerBudgetConfig{Invalid: true}
		}
		if amount == 0 {
			delete(config.Budgets, name)
		} else {
			config.Budgets[name] = amount
		}
	}
	return config
}

func validProviderBudget(amount float64) bool {
	return amount > 0 && amount <= 1e9 && !math.IsNaN(amount)
}

type providerReportTotals struct {
	PendingRequests int64   `json:"pending_requests"`
	LegacyUSD       float64 `json:"legacy_usd"`
	Requests        int64   `json:"requests"`
	Failed          int64   `json:"failed"`
	TotalTokens     int64   `json:"total_tokens"`
	CostUSD         float64 `json:"cost_usd"`
	UnpricedTokens  int64   `json:"unpriced_tokens"`
}

type providerReportPoint struct {
	Bucket string `json:"bucket"`
	providerReportTotals
}

type providerReportBudget struct {
	PendingRequests int64   `json:"pending_requests"`
	LegacyUSD       float64 `json:"legacy_usd"`
	LimitUSD        float64 `json:"limit_usd"`
	CostUSD         float64 `json:"cost_usd"`
	UnpricedTokens  int64   `json:"unpriced_tokens"`
	MonthStart      int64   `json:"month_start"`
	MonthEnd        int64   `json:"month_end"`
	Month           string  `json:"month"`
	Status          string  `json:"status"`
}

type pendingGroup struct {
	Model    string `json:"model"`
	Reason   string `json:"reason"`
	Requests int64  `json:"requests"`
	Tokens   int64  `json:"tokens"`
}
type providerReport struct {
	Pending        []pendingGroup        `json:"pending"`
	Catalog        string                `json:"catalog"`
	LastPriceCheck string                `json:"last_price_check,omitempty"`
	Metrics        *providerRow          `json:"metrics,omitempty"`
	Members        []string              `json:"members,omitempty"`
	TrendStart     string                `json:"trend_start,omitempty"`
	TrendEnd       string                `json:"trend_end,omitempty"`
	TrendTruncated bool                  `json:"trend_truncated"`
	Provider       string                `json:"provider"`
	Window         string                `json:"window"`
	Totals         providerReportTotals  `json:"totals"`
	Statuses       map[string]int64      `json:"statuses"`
	Trend          []providerReportPoint `json:"trend"`
	Models         []modelRow            `json:"models"`
	Recent         []recentRow           `json:"recent"`
	ModelPage      int                   `json:"model_page"`
	RecentPage     int                   `json:"recent_page"`
	MoreModels     bool                  `json:"more_models"`
	MoreRecent     bool                  `json:"more_recent"`
	Budget         providerReportBudget  `json:"budget"`
}

const providerReportModelPageSize = 20
const providerReportRecentPageSize = 30

func handleProviderReport(req managementRequest) managementResponse {
	if !strings.EqualFold(req.Method, http.MethodGet) {
		return jsonResponse(http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
	name := firstQuery(req.Query, "provider", "")
	if name == "" || len(name) > 1024 {
		return jsonResponse(http.StatusBadRequest, map[string]string{"error": "invalid_provider"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, _, err := globalStore.open(ctx)
	if err == nil {
		budget := sharedProviderBudgets.Load()
		if budget == nil {
			budget = &providerBudgetConfig{}
		}
		inventory := readProviderInventory()
		entries := inventory.entries
		module := firstQuery(req.Query, "view", "") == "module"
		if module {
			entries = inventory.moduleEntries()
		}
		prices, err := loadLegacyCatalog(ctx, db)
		if err != nil {
			return jsonResponse(503, map[string]string{"error": "legacy_prices_unavailable"})
		}
		report, reportErr := queryProviderReport(ctx, db, name, firstQuery(req.Query, "window", "24h"),
			parseInt(firstQuery(req.Query, "model_page", "1"), 1, 1, 1000),
			parseInt(firstQuery(req.Query, "recent_page", "1"), 1, 1, 1000), time.Now(), entries, prices, *budget, reportFilter{module: module, category: firstQuery(req.Query, "recent_status", "all"), failures: firstQuery(req.Query, "recent_status", "all") == "failed"})
		if reportErr == nil {
			if module {
				seen := map[string]bool{}
				for _, part := range inventory.modules {
					if part.Name == name && part.Member != "" && !seen[part.Member] {
						report.Members = append(report.Members, part.Member)
						seen[part.Member] = true
					}
				}
			}
			response := jsonResponse(http.StatusOK, report)
			response.Headers["cache-control"] = []string{"no-store"}
			return response
		}
	}
	return jsonResponse(http.StatusServiceUnavailable, map[string]string{"error": "provider_report_unavailable"})
}

type reportFilter struct {
	module, failures bool
	category         string
}

func queryProviderReport(ctx context.Context, db *sql.DB, name, window string, modelPage, recentPage int, now time.Time, entries []providerConfigEntry, prices map[string]modelPrice, budget providerBudgetConfig, options ...reportFilter) (providerReport, error) {
	since, window := windowStartAt(window, now)
	expr := cpaProviderSQLWithEntries(entries)
	scope := usageScopeSQLWithEntries("other", entries)
	if len(options) > 0 && options[0].module {
		scope = moduleScopeSQL(entries)
	}
	where := "requested_at >= ? AND requested_at < ? AND " + scope + " AND " + expr + " = ?"
	args := []any{since, now.Unix() + 1, name}
	out := providerReport{Provider: name, Window: window, ModelPage: modelPage, RecentPage: recentPage,
		Statuses: map[string]int64{"ok": 0, "401": 0, "402": 0, "403": 0, "429": 0, "5xx": 0, "other": 0},
		Trend:    []providerReportPoint{}, Models: []modelRow{}, Recent: []recentRow{}}
	format := "%Y-%m-%d"
	if window == "24h" || window == "today" {
		format += " %H:00"
	}
	state := globalModelPriceUpdater.status()
	out.Catalog = "LiteLLM"
	if state.URL != "" && state.URL != defaultModelPriceURL {
		out.Catalog = "custom"
	}
	out.LastPriceCheck = firstNonEmptyString(state.LastCheckedAt, state.LastUpdatedAt)
	points, modelCosts, err := providerReportAggregates(ctx, db, &out, where, args, format, prices)
	if err != nil {
		return out, err
	}
	if len(options) > 0 && options[0].module {
		rows, err := queryProviderMetrics(ctx, db, entries, where, args, 1)
		if err != nil {
			return out, err
		}
		metrics := providerRow{Provider: name}
		if len(rows) > 0 {
			metrics = rows[0]
		}
		metrics.CostUSD, metrics.UnpricedTokens, metrics.Failed = out.Totals.CostUSD, out.Totals.UnpricedTokens, out.Totals.Failed
		metrics.PendingRequests, metrics.LegacyUSD = out.Totals.PendingRequests, out.Totals.LegacyUSD
		metrics.CostAvailable = metrics.PendingRequests == 0 && costAvailable(metrics.TotalTokens, metrics.UnpricedTokens)
		out.Metrics = &metrics
	}
	out.Trend = points
	if len(points) > 0 {
		out.TrendStart, out.TrendEnd = points[0].Bucket, points[len(points)-1].Bucket
	}
	models, err := queryModelPage(ctx, db, expr, where, args, providerReportModelPageSize+1, (modelPage-1)*providerReportModelPageSize)
	if err != nil {
		return out, err
	}
	if out.MoreModels = len(models) > providerReportModelPageSize; out.MoreModels {
		models = models[:providerReportModelPageSize]
	}
	for index := range models {
		row := &models[index]
		cost := modelCosts[[2]string{row.Model, row.Alias}]
		row.CostUSD, row.UnpricedTokens = cost.CostUSD, cost.UnpricedTokens
		row.CostAvailable = costAvailable(row.TotalTokens, row.UnpricedTokens)
		if err = displayModelPrice(ctx, db, row, name, cost); err != nil {
			return out, err
		}
	}
	out.Models = append(out.Models, models...)
	recentWhere := where
	if len(options) > 0 && options[0].failures {
		recentWhere += " AND (failed=1 OR (status_code<>0 AND status_code NOT BETWEEN 200 AND 299))"
	}
	if len(options) > 0 {
		recentWhere += recentFailureFilter(options[0].category)
	}
	recent, err := queryRecentPage(ctx, db, expr, recentWhere, args, providerReportRecentPageSize+1, (recentPage-1)*providerReportRecentPageSize, prices)
	if err != nil {
		return out, err
	}
	if out.MoreRecent = len(recent) > providerReportRecentPageSize; out.MoreRecent {
		recent = recent[:providerReportRecentPageSize]
	}
	out.Recent = append(out.Recent, recent...)
	out.Budget, err = queryProviderBudget(ctx, db, where, name, now, prices, budget)
	return out, err
}

const providerCostColumns = `COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)`

func providerReportAggregates(ctx context.Context, db *sql.DB, out *providerReport, where string, args []any, format string, prices map[string]modelPrice) ([]providerReportPoint, map[[2]string]costSummary, error) {
	rows, err := db.QueryContext(ctx, `SELECT strftime(?, requested_at, 'unixepoch', 'localtime') AS bucket,
model, alias, provider, service_tier, status_code, failed, coalesce(c.category,''),bill_rate>0, SUM(request_count), `+providerCostColumns+`
FROM billing_reporting LEFT JOIN usage_context c ON c.event_id=id WHERE `+where+` GROUP BY bucket, model, alias, provider, service_tier, status_code, failed,c.category,bill_rate>0,bill_status ORDER BY bucket`, append([]any{format}, args...)...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	points := make([]providerReportPoint, 0)
	groups := map[[2]string]pendingGroup{}
	modelCosts := make(map[[2]string]costSummary)
	for rows.Next() {
		var bucket string
		var event costTokenRow
		var status int
		var failed, hasRate bool
		var category string
		var requests int64
		if err := rows.Scan(&bucket, &event.Model, &event.Alias, &event.Provider, &event.ServiceTier, &status, &failed, &category, &hasRate, &requests,
			&event.InputTokens, &event.OutputTokens, &event.CachedTokens, &event.CacheReadTokens, &event.CacheCreationTokens, &event.TotalTokens, &event.Status, &event.RecordedCost, &event.Count); err != nil {
			return nil, nil, err
		}
		if len(points) == 0 || points[len(points)-1].Bucket != bucket {
			points = append(points, providerReportPoint{Bucket: bucket})
		}
		if category == "" {
			category = providerStatusCategory(status, failed)
		}
		out.Statuses[category] += requests
		var cost costSummary
		addCost(&cost, event, prices)
		if cost.PendingRequests > 0 {
			reason := "no_quote"
			switch {
			case event.Status == "missing_usage" && failed:
				reason = "failed_missing_usage"
			case event.Status == "missing_usage":
				reason = "missing_usage"
			case event.Status == "legacy" || event.Status == "legacy_pending":
				reason = "legacy_pending"
			case hasRate:
				reason = "incomplete_rate"
			}
			k := [2]string{event.Model, reason}
			g := groups[k]
			g.Model = event.Model
			g.Reason = reason
			g.Requests += cost.PendingRequests
			g.Tokens += cost.UnpricedTokens
			groups[k] = g
		}
		key := [2]string{event.Model, event.Alias}
		modelCost := modelCosts[key]
		modelCost.PendingRequests += cost.PendingRequests
		modelCost.LegacyUSD += cost.LegacyUSD
		modelCost.CostUSD += cost.CostUSD
		modelCost.UnpricedTokens += cost.UnpricedTokens
		modelCosts[key] = modelCost
		for _, totals := range []*providerReportTotals{&out.Totals, &points[len(points)-1].providerReportTotals} {
			totals.Requests += requests
			if category != "ok" {
				totals.Failed += requests
			}
			totals.TotalTokens += event.TotalTokens
			totals.PendingRequests += cost.PendingRequests
			totals.LegacyUSD += cost.LegacyUSD
			totals.CostUSD += cost.CostUSD
			totals.UnpricedTokens += cost.UnpricedTokens
		}
	}
	for _, g := range groups {
		out.Pending = append(out.Pending, g)
	}
	sort.Slice(out.Pending, func(i, j int) bool {
		a, b := out.Pending[i], out.Pending[j]
		if a.Requests != b.Requests {
			return a.Requests > b.Requests
		}
		if a.Model != b.Model {
			return a.Model < b.Model
		}
		return a.Reason < b.Reason
	})
	if len(points) > 240 {
		out.TrendTruncated = true
		points = points[len(points)-240:]
	}
	return points, modelCosts, rows.Err()
}

func providerStatusCategory(status int, failed bool) string {
	if status == 599 {
		return "legacy_599"
	}
	return usageCategory(status, failed)
}
func usageCategory(status int, failed bool) string {
	if failed && status == 0 {
		return "unknown"
	}
	if status == 499 {
		return "cancelled"
	}
	switch status {
	case 401:
		return "401"
	case 402:
		return "402"
	case 403:
		return "403"
	case 429:
		return "429"
	}
	if status >= 500 && status < 600 {
		return "5xx"
	}
	if !failed && (status == 0 || status >= 200 && status < 300) {
		return "ok"
	}
	return "other"
}

func queryProviderBudget(ctx context.Context, db *sql.DB, where, name string, now time.Time, prices map[string]modelPrice, config providerBudgetConfig) (providerReportBudget, error) {
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	budget := providerReportBudget{LimitUSD: config.Budgets[name], MonthStart: month.Unix(), MonthEnd: month.AddDate(0, 1, 0).Unix(), Month: month.Format("2006-01"), Status: "not_configured"}
	if config.Invalid {
		budget.Status = "invalid_config"
		return budget, nil
	}

	rows, err := queryCostRows(ctx, db, `SELECT model, alias, provider, service_tier, `+providerCostColumns+`
FROM billing_reporting WHERE `+where+` GROUP BY model, alias, provider, service_tier,bill_status`, budget.MonthStart, now.Unix()+1, name)
	if err != nil {
		return budget, err
	}
	cost := summarizeCost(rows, prices)
	budget.CostUSD, budget.UnpricedTokens = cost.CostUSD, cost.UnpricedTokens
	budget.PendingRequests, budget.LegacyUSD = cost.PendingRequests, cost.LegacyUSD
	if budget.LimitUSD == 0 {
		return budget, nil
	}
	budget.Status = "under"
	switch {
	case budget.CostUSD >= budget.LimitUSD:
		budget.Status = "over"
	case budget.CostUSD >= budget.LimitUSD*0.8:
		budget.Status = "warning"
	case budget.PendingRequests > 0:
		budget.Status = "incomplete"
	}
	return budget, nil
}
