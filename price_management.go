package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

var legacyCatalog struct {
	sync.Mutex
	db     *sql.DB
	prices map[string]modelPrice
}

func loadLegacyCatalog(ctx context.Context, db *sql.DB) (map[string]modelPrice, error) {
	legacyCatalog.Lock()
	defer legacyCatalog.Unlock()
	if legacyCatalog.db == db {
		return legacyCatalog.prices, nil
	}
	var raw []byte
	err := db.QueryRowContext(ctx, "SELECT prices FROM legacy_catalog WHERE id=1").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		prices := previousPriceCatalog()
		raw, err = json.Marshal(prices)
		if err == nil {
			_, err = db.ExecContext(ctx, "INSERT OR IGNORE INTO legacy_catalog VALUES(1,?)", raw)
		}
		if err == nil {
			err = db.QueryRowContext(ctx, "SELECT prices FROM legacy_catalog WHERE id=1").Scan(&raw)
		}
	}
	if err != nil {
		return nil, err
	}
	var prices map[string]modelPrice
	if err = json.Unmarshal(raw, &prices); err != nil {
		return nil, err
	}
	legacyCatalog.db, legacyCatalog.prices = db, prices
	return prices, nil
}

type meterPrice struct {
	Name string   `json:"name"`
	Unit string   `json:"unit"`
	USD  *float64 `json:"usd"`
}
type priceRuleInput struct {
	Meter     *meterPrice `json:"meter,omitempty"`
	Effective string      `json:"effective_from"`
	Input     *float64    `json:"input"`
	Output    *float64    `json:"output"`
	Cache     *float64    `json:"cache_read"`
	Binding   string      `json:"binding"`
}

func (r priceRuleInput) valid() bool {
	if parseRateDate(r.Effective) <= 0 || len(r.Binding) > 256 {
		return false
	}
	if m := r.Meter; m != nil {
		return r.Binding == "" && r.Input == nil && r.Output == nil && r.Cache == nil && strings.Contains(m.Name, ":") && len(m.Name) <= 192 && strings.TrimSpace(m.Unit) != "" && len(m.Unit) <= 64 && m.USD != nil && *m.USD >= 0 && *m.USD <= 1e9 && !math.IsNaN(*m.USD) && !math.IsInf(*m.USD, 0)
	}
	if r.Binding != "" {
		return r.Input == nil && r.Output == nil && r.Cache == nil
	}
	if r.Input == nil || r.Output == nil {
		return false
	}
	for _, v := range []*float64{r.Input, r.Output, r.Cache} {
		if v != nil && (*v < 0 || *v > 1e9 || math.IsNaN(*v) || math.IsInf(*v, 0)) {
			return false
		}
	}
	return true
}
func detailRoute(endpoint, provider string) (string, bool) {
	if strings.HasPrefix(endpoint, "pool:") {
		return billingRoute("", strings.TrimPrefix(endpoint, "pool:")), false
	}
	for _, m := range readProviderInventory().modules {
		if m.Name == endpoint {
			upstream := m.Credential.Provider
			if upstream == "OpenAI" {
				upstream = endpoint
			}
			return billingRoute(m.Credential.BaseURL, upstream), true
		}
	}
	return billingRoute("", provider), false
}
func handleModelPrice(req managementRequest) managementResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	endpoint := firstQuery(req.Query, "endpoint", "")
	model := normalizeModelName(firstQuery(req.Query, "model", ""))
	provider := firstQuery(req.Query, "provider", endpoint)
	failure := func(status int, msg string) managementResponse {
		return jsonResponse(status, map[string]string{"error": msg})
	}
	if endpoint == "" || model == "" || len(endpoint) > 1024 || len(model) > 256 {
		return failure(400, "invalid_model_or_endpoint")
	}
	route, editable := detailRoute(endpoint, provider)
	db, _, err := globalStore.open(ctx)
	if err != nil {
		return failure(503, "database_unavailable")
	}
	// Use the origin recorded with the request when a gateway has a custom name.
	var recorded string
	err = db.QueryRowContext(ctx, "SELECT route FROM usage_bill WHERE endpoint=? AND model=? ORDER BY at DESC LIMIT 1", endpoint, model).Scan(&recorded)
	if err == nil {
		route = recorded
	} else if !errors.Is(err, sql.ErrNoRows) {
		return failure(503, "price_read_failed")
	}
	if req.Method == "POST" {
		var rule priceRuleInput
		if !editable || len(req.Body) > 4096 || json.Unmarshal(req.Body, &rule) != nil || !rule.valid() {
			return failure(400, "invalid_contract_or_binding")
		}
		price := modelPrice{Source: "contract", Meter: rule.Meter, Effective: parseRateDate(rule.Effective)}
		if rule.Input != nil {
			price.Prompt, price.Completion = *rule.Input, *rule.Output
			if rule.Cache != nil {
				price.CacheRead, price.CacheReadSet = *rule.Cache, true
			}
		}
		raw, _ := json.Marshal(price)
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return failure(503, "rule_write_failed")
		}
		defer tx.Rollback()
		_, err = tx.ExecContext(ctx, `INSERT INTO rate_versions(endpoint,model,route,starts,price,contract,binding) VALUES(?,?,'',?,?,1,?) ON CONFLICT DO NOTHING`, endpoint, model, price.Effective, string(raw), normalizeModelName(rule.Binding))
		if err == nil {
			v, e := versionAt(ctx, tx, endpoint, model, "", price.Effective, true)
			saved, _ := json.Marshal(v.Price)
			if e != nil || string(saved) != string(raw) || v.Binding != normalizeModelName(rule.Binding) {
				return failure(409, "effective_date_already_used")
			}
			if firstQuery(req.Query, "preview", "") == "1" {
				count, e := previewBackfill(ctx, tx, endpoint, model, price.Effective)
				if e != nil {
					return failure(503, "preview_failed")
				}
				return jsonResponse(200, map[string]any{"effective_from": rule.Effective, "backfill_requests": count})
			}
			_, err = tx.ExecContext(ctx, "UPDATE billing_epoch SET revision=revision+1")
		}
		if err != nil || tx.Commit() != nil {
			return failure(503, "rule_write_failed")
		}
		if err = revisitPending(ctx, db, endpoint, model); err != nil {
			return failure(503, "rate_saved_retry_pending")
		}
	} else if req.Method != "GET" {
		return failure(405, "method_not_allowed")
	}
	prices := readModelPricesFromFile()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return failure(503, "price_history_unavailable")
	}
	defer tx.Rollback()
	var epoch int64
	if err = tx.QueryRowContext(ctx, "SELECT started FROM billing_epoch").Scan(&epoch); err != nil {
		return failure(503, "epoch_unavailable")
	}
	now := time.Now().Unix()
	version, err := chooseVersion(ctx, tx, endpoint, model, route, now, catalogObserved(epoch), prices)
	current := any(nil)
	if err == nil {
		current = version
	} else if !errors.Is(err, sql.ErrNoRows) {
		return failure(503, "price_history_unavailable")
	}
	history := []rateVersion{}
	rows, err := tx.QueryContext(ctx, `SELECT id,starts,price,binding FROM rate_versions WHERE (endpoint=? AND model=?) OR (endpoint='' AND ((route=? AND model=?) OR (model IN (SELECT binding FROM rate_versions WHERE endpoint=? AND model=?) AND id IN (SELECT rate FROM usage_bill WHERE endpoint=? AND model=?)))) ORDER BY starts DESC,id DESC`, endpoint, model, route, model, endpoint, model, endpoint, model)
	if err != nil {
		return failure(503, "price_history_unavailable")
	}
	for rows.Next() {
		var v rateVersion
		var raw string
		if rows.Scan(&v.ID, &v.Starts, &raw, &v.Binding) != nil || json.Unmarshal([]byte(raw), &v.Price) != nil {
			rows.Close()
			return failure(503, "price_history_unavailable")
		}
		history = append(history, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || tx.Commit() != nil {
		return failure(503, "price_history_unavailable")
	}
	tiers := []string{}
	entries := readProviderInventory().moduleEntries()
	where := cpaProviderSQLWithEntries(entries) + "=?"
	args := []any{model, endpoint}
	if endpoint == "pool:codex" || endpoint == "pool:xai" {
		where = usageScopeSQL(strings.TrimPrefix(endpoint, "pool:"))
		args = []any{model}
	}
	rows, err = db.QueryContext(ctx, "SELECT DISTINCT service_tier FROM usage_reporting WHERE lower(model)=? AND "+where+" ORDER BY service_tier", args...)
	if err != nil {
		return failure(503, "tiers_unavailable")
	}
	for rows.Next() {
		var tier string
		if err = rows.Scan(&tier); err != nil {
			break
		}
		tiers = append(tiers, firstNonEmptyString(tier, "default"))
	}
	scanErr := rows.Err()
	rows.Close()
	if err != nil || scanErr != nil {
		return failure(503, "tiers_unavailable")
	}
	st := globalModelPriceUpdater.status()
	source := "LiteLLM"
	if st.URL != "" && st.URL != defaultModelPriceURL {
		source = "custom"
	}
	return jsonResponse(200, map[string]any{"current": current, "history": history, "tiers": tiers, "route": route, "catalog": source, "editable": editable, "last_checked": firstNonEmptyString(st.LastCheckedAt, st.LastUpdatedAt), "auto_update": st.Enabled, "interval_hours": st.IntervalHours, "next_check": nextPriceCheck(st), "unit": "USD / 1M tokens"})
}
func nextPriceCheck(st modelPriceUpdateState) string {
	if !st.Enabled {
		return ""
	}
	t, err := time.Parse(time.RFC3339, firstNonEmptyString(st.LastUpdatedAt, st.LastCheckedAt))
	if err != nil {
		return ""
	}
	next := t.Add(time.Duration(st.IntervalHours) * time.Hour)
	if next.Before(time.Now()) {
		checked, _ := time.Parse(time.RFC3339, st.LastCheckedAt)
		next = checked.Add(15 * time.Minute)
	}
	return next.Format(time.RFC3339)
}
func catalogObserved(epoch int64) int64 {
	parsedPriceFile.Lock()
	defer parsedPriceFile.Unlock()
	if parsedPriceFile.info != nil && parsedPriceFile.info.ModTime().Unix() > epoch {
		return parsedPriceFile.info.ModTime().Unix()
	}
	return epoch
}

// Preserve the pre-upgrade estimator, including directory aliases and flat
// token rates on multimodal entries. Only legacy reporting uses this snapshot.
func previousPriceCatalog() map[string]modelPrice {
	prices := defaultModelPrices()
	var entries map[string]map[string]any
	raw, err := os.ReadFile(modelPriceFilePath())
	if err != nil || json.Unmarshal(raw, &entries) != nil {
		return prices
	}
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	old := map[string]modelPrice{}
	for _, k := range keys {
		entry := entries[k]
		p, ok := modelPriceFromJSON(entry)
		if !ok {
			continue
		}
		if len(p.Media) > 0 && p.Prompt == 0 && p.Completion == 0 {
			delete(prices, normalizeModelName(k))
			continue
		}
		p.Media = nil
		old[k] = p
		if provider := stringFromAny(entry["litellm_provider"]); provider != "" {
			registerPriceCandidate(prices, provider+"/"+k, p)
		}
		if id := firstNonEmptyString(stringFromAny(entry["source_model_id"]), stringFromAny(entry["sourceModelId"])); id != "" {
			registerPriceCandidate(prices, id, p)
		}
	}
	for _, k := range keys {
		p, ok := old[k]
		if !ok {
			continue
		}
		ns, id, _ := strings.Cut(k, "/")
		if id == "" || strings.Contains(id, "/") {
			continue
		}
		switch ns {
		case "openai", "anthropic", "gemini", "xai", "deepseek", "xiaomi_mimo", "moonshot", "minimax", "zai":
			registerPriceCandidate(prices, id, p)
		}
	}
	for k, p := range old {
		prices[normalizeModelName(k)] = p
	}
	return prices
}

// Evaluate the same dated contract and charge logic as the writer. The caller
// rolls back both the proposed contract and any catalog versions it resolved.
func previewBackfill(ctx context.Context, tx *sql.Tx, endpoint, model string, start int64) (int, error) {
	var epoch int64
	if err := tx.QueryRowContext(ctx, "SELECT started FROM billing_epoch").Scan(&epoch); err != nil {
		return 0, err
	}
	prices := readModelPricesFromFile()
	rows, err := tx.QueryContext(ctx, `SELECT at,route,measurement FROM usage_bill WHERE endpoint=? AND model=? AND at>=?
 AND at<coalesce((SELECT min(starts) FROM rate_versions WHERE endpoint=? AND model=? AND contract=1 AND starts>?),9223372036854775807)
 AND status IN ('missing_usage','pending')`, endpoint, model, start, endpoint, model, start)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var count int
	for rows.Next() {
		var at int64
		var route, raw string
		var input chargeInput
		if err := rows.Scan(&at, &route, &raw); err != nil {
			return 0, err
		}
		if err := json.Unmarshal([]byte(raw), &input); err != nil {
			return 0, err
		}
		v, err := chooseVersion(ctx, tx, endpoint, model, route, at, catalogObserved(epoch), prices)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		input.At = at
		if status, _ := charge(v.Price, model, input); settled(status) {
			count++
		}
	}
	return count, rows.Err()
}
