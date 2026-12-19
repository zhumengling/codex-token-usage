package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type modelPrice struct {
	Meter                       *meterPrice `json:",omitempty"`
	Schedule                    string
	Publisher                   string
	InputMissing, OutputMissing bool
	Source                      string
	Effective                   int64
	Mode                        string
	Media                       map[string]float64
	Prompt                      float64
	Completion                  float64
	Cache                       float64
	CacheRead                   float64
	CacheCreation               float64
	CacheSet                    bool
	CacheReadSet                bool
	CacheCreateSet              bool
	Priority                    modelTierPrice
	Flex                        modelTierPrice
}

type modelTierPrice struct {
	Prompt         float64
	Completion     float64
	CacheRead      float64
	CacheCreation  float64
	PromptSet      bool
	CompletionSet  bool
	CacheReadSet   bool
	CacheCreateSet bool
}

type costTokenRow struct {
	Status              string
	RecordedCost        float64
	Count               int64
	Model               string
	Alias               string
	Provider            string
	ServiceTier         string
	InputTokens         int64
	OutputTokens        int64
	CachedTokens        int64
	CacheReadTokens     int64
	CacheCreationTokens int64
	TotalTokens         int64
}

type costSummary struct {
	PendingRequests int64
	LegacyUSD       float64
	CostUSD         float64
	UnpricedTokens  int64
}

func defaultModelPrices() map[string]modelPrice {
	prices := map[string]modelPrice{
		// Base USD / million tokens. The DeepSeek estimate uses the published peak rate.
		"deepseek-v4.1-flash":         {Prompt: .30, Completion: 1.20, CacheRead: .006, CacheReadSet: true},
		"deepseek-v4.1-flash-1017":    {Prompt: .30, Completion: 1.20, CacheRead: .006, CacheReadSet: true},
		"mimo-v2.6-pro":               {Prompt: .435, Completion: .87, CacheRead: .0036, CacheReadSet: true},
		"stealth/space-bunny-alpha":   {}, // OpenRouter's retired free preview.
		"gpt-5.5":                     {Prompt: 5, Completion: 30, Cache: 0.50, CacheSet: true},
		"openai/gpt-5.5":              {Prompt: 5, Completion: 30, Cache: 0.50, CacheSet: true},
		"gpt-5.4":                     {Prompt: 2.50, Completion: 15, Cache: 0.25, CacheSet: true},
		"openai/gpt-5.4":              {Prompt: 2.50, Completion: 15, Cache: 0.25, CacheSet: true},
		"gpt-5.4-mini":                {Prompt: 0.75, Completion: 4.50, Cache: 0.075, CacheSet: true},
		"openai/gpt-5.4-mini":         {Prompt: 0.75, Completion: 4.50, Cache: 0.075, CacheSet: true},
		"gpt-5.4-nano":                {Prompt: 0.20, Completion: 1.25, Cache: 0.02, CacheSet: true},
		"gpt-4o":                      {Prompt: 2.50, Completion: 10, Cache: 1.25, CacheSet: true},
		"gpt-4o-mini":                 {Prompt: 0.15, Completion: 0.60, Cache: 0.075, CacheSet: true},
		"claude-sonnet-4.5":           {Prompt: 3, Completion: 15, Cache: 0.30, CacheRead: 0.30, CacheCreation: 3.75, CacheSet: true, CacheReadSet: true, CacheCreateSet: true},
		"anthropic/claude-sonnet-4.5": {Prompt: 3, Completion: 15, Cache: 0.30, CacheRead: 0.30, CacheCreation: 3.75, CacheSet: true, CacheReadSet: true, CacheCreateSet: true},
		"claude-3-5-sonnet-20241022":  {Prompt: 3, Completion: 15, Cache: 0.30, CacheRead: 0.30, CacheCreation: 3.75, CacheSet: true, CacheReadSet: true, CacheCreateSet: true},
		"gemini/gemini-2.5-pro":       {Prompt: 1.25, Completion: 10, Cache: 0.125, CacheRead: 0.125, CacheSet: true, CacheReadSet: true},
		"gemini-2.5-pro":              {Prompt: 1.25, Completion: 10, Cache: 0.125, CacheRead: 0.125, CacheSet: true, CacheReadSet: true},
		"deepseek/deepseek-chat":      {Prompt: 0.28, Completion: 0.42, Cache: 0.028, CacheRead: 0.028, CacheCreation: 0, CacheSet: true, CacheReadSet: true, CacheCreateSet: true},
		"deepseek-chat":               {Prompt: 0.28, Completion: 0.42, Cache: 0.028, CacheRead: 0.028, CacheCreation: 0, CacheSet: true, CacheReadSet: true, CacheCreateSet: true},
		"gpt-4.1":                     {Prompt: 2, Completion: 8, CacheRead: 0.50, CacheReadSet: true},
		"gpt-4.1-mini":                {Prompt: 0.40, Completion: 1.60, CacheRead: 0.10, CacheReadSet: true},
		"gpt-4.1-nano":                {Prompt: 0.10, Completion: 0.40, CacheRead: 0.025, CacheReadSet: true},
		"deepseek-v4-pro":             {Prompt: 1.74, Completion: 3.48},
		"deepseek-v4-flash":           {Prompt: 0.19, Completion: 0.51},
		"kimi-k2.6":                   {Prompt: 0.95, Completion: 4, CacheRead: 0.16, CacheReadSet: true},
		"glm-5.1":                     {Prompt: 1.40, Completion: 4.40, CacheRead: 0.26, CacheReadSet: true},
		"glm-5.2":                     {Prompt: 1.40, Completion: 4.40, CacheRead: 0.26, CacheReadSet: true},
		"minimax-m2.5":                {Prompt: 0.36, Completion: 1.44},
	}
	for model, price := range readModelPricesFromFile() {
		prices[normalizeModelName(model)] = price
	}
	return prices
}

// Published maps are immutable. The updater atomically replaces the catalog file.
var parsedPriceFile struct {
	sync.Mutex
	path   string
	info   os.FileInfo
	prices map[string]modelPrice
}

func readModelPricesFromFile() map[string]modelPrice {
	_ = migrateLegacyModelPriceFile()
	globalModelPriceUpdater.ensureFresh()
	path := modelPriceFilePath()
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	parsedPriceFile.Lock()
	defer parsedPriceFile.Unlock()
	if prev := parsedPriceFile.info; prev != nil && path == parsedPriceFile.path && os.SameFile(prev, info) && prev.ModTime().Equal(info.ModTime()) && prev.Size() == info.Size() {
		return parsedPriceFile.prices
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var entries map[string]map[string]any
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}
	prices := indexCatalogPrices(entries)
	parsedPriceFile.path, parsedPriceFile.info, parsedPriceFile.prices = path, info, prices
	return prices
}

func indexCatalogPrices(entries map[string]map[string]any) map[string]modelPrice {
	prices := make(map[string]modelPrice, len(entries))
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, model := range names {
		entry := entries[model]
		price, ok := catalogPrice(model, entry)
		if !ok {
			continue
		}
		// Only explicitly confirmed equivalences share a price. Keep the namespace.
		if aliases, ok := entry["confirmed_aliases"].([]any); ok {
			for _, v := range aliases {
				if alias, ok := v.(string); ok && alias != "" {
					registerPriceCandidate(prices, price.Publisher+"/"+alias, price)
				}
			}
		}
		if provider := stringFromAny(entry["litellm_provider"]); provider != "" {
			registerPriceCandidate(prices, provider+"/"+model, price)
		}

	}
	// Prefer the publisher's catalog for unqualified model IDs; reseller rates stay namespaced.
	for _, model := range names {
		namespace, short, ok := strings.Cut(model, "/")
		if !ok || strings.Contains(short, "/") {
			continue
		}
		switch namespace {
		case "openai", "anthropic", "gemini", "xai", "deepseek", "xiaomi_mimo", "moonshot", "minimax", "zai":
			if price, ok := catalogPrice(model, entries[model]); ok {
				registerPriceCandidate(prices, short, price)
			}
		}
	}
	// Explicit prices (including administrator-supplied entries) take precedence.
	for _, model := range names {
		if price, ok := catalogPrice(model, entries[model]); ok {
			prices[normalizeModelName(model)] = price
		}
	}

	return prices
}

func modelPriceFromJSON(entry map[string]any) (modelPrice, bool) {
	var price modelPrice
	price.Mode = stringFromAny(entry["mode"])
	price.Effective = parseRateDate(stringFromAny(entry["effective_from"]))
	price.Media = mediaPrices(entry)
	var inOK, outOK bool
	price.Prompt, inOK = numericField(entry, "prompt", "prompt_price_per_1m", "prompt_price_per1_m")
	if !inOK {
		price.Prompt, inOK = numericField(entry, "input_cost_per_token")
		price.Prompt *= 1e6
	}
	price.Completion, outOK = numericField(entry, "completion", "completion_price_per_1m", "completion_price_per1_m")
	if !outOK {
		price.Completion, outOK = numericField(entry, "output_cost_per_token")
		price.Completion *= 1e6
	}
	price.InputMissing, price.OutputMissing = !inOK, !outOK
	if (!inOK || !outOK) && len(price.Media) == 0 {
		return modelPrice{}, false
	}
	if v, ok := firstPresentFloat(entry, "cache", "cache_price_per_1m", "cache_price_per1_m", "input_cost_per_token_cache_hit", "cache_read_input_token_cost"); ok {
		if strings.Contains(detectedPriceKey(entry, "cache", "cache_price_per_1m", "cache_price_per1_m", "input_cost_per_token_cache_hit", "cache_read_input_token_cost"), "_cost") {
			v = perTokenToPerMillion(v)
		}
		price.Cache = v
		price.CacheSet = true
	}
	if v, ok := firstPresentFloat(entry, "cacheRead", "cache_read", "cache_read_per_1m", "cache_read_input_token_cost"); ok {
		if strings.Contains(detectedPriceKey(entry, "cacheRead", "cache_read", "cache_read_per_1m", "cache_read_input_token_cost"), "_cost") {
			v = perTokenToPerMillion(v)
		}
		price.CacheRead = v
		price.CacheReadSet = true
	}
	if v, ok := firstPresentFloat(entry, "cacheCreation", "cache_creation", "cache_creation_per_1m", "cache_creation_price_per_1m", "cache_creation_price_per1_m", "cache_creation_input_token_cost"); ok {
		if strings.Contains(detectedPriceKey(entry, "cacheCreation", "cache_creation", "cache_creation_per_1m", "cache_creation_price_per_1m", "cache_creation_price_per1_m", "cache_creation_input_token_cost"), "_cost") {
			v = perTokenToPerMillion(v)
		}
		price.CacheCreation = v
		price.CacheCreateSet = true
	}
	price.Priority = modelTierPriceFromJSON(entry, "priority")
	price.Flex = modelTierPriceFromJSON(entry, "flex")
	if len(price.Media) == 0 && price.Prompt <= 0 && price.Completion <= 0 {
		// Explicit zero token rates are valid, unlike missing or non-token prices.
		in, inOK := numericField(entry, "input_cost_per_token", "prompt")
		out, outOK := numericField(entry, "output_cost_per_token", "completion")
		if !inOK || !outOK || in != 0 || out != 0 || (price.Mode != "" && price.Mode != "chat" && price.Mode != "completion") {
			return modelPrice{}, false
		}
	}
	return price, true
}

func registerPriceCandidate(prices map[string]modelPrice, model string, price modelPrice) {
	key := normalizeModelName(model)

	key = strings.Trim(key, "/")
	if key == "" {
		return
	}
	prices[key] = price
	if strings.HasSuffix(key, " openai") {
		alias := strings.TrimSpace(strings.TrimSuffix(key, " openai"))
		if alias != "" {
			prices[alias] = price
		}
	}
}

func applyCosts(ctx context.Context, db *sql.DB, since int64, totals *totalsRow, prices map[string]modelPrice, scope string) error {
	rows, err := queryCostRows(ctx, db, `
SELECT model, alias, provider, service_tier,
COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)
FROM billing_reporting
WHERE requested_at >= ? AND `+usageScopeSQL(scope)+`
GROUP BY model, alias, provider, service_tier,bill_status`, since)
	if err != nil {
		return err
	}
	sum := summarizeCost(rows, prices)
	totals.PendingRequests, totals.LegacyUSD = sum.PendingRequests, sum.LegacyUSD
	totals.CostUSD = sum.CostUSD
	totals.UnpricedTokens = sum.UnpricedTokens
	totals.CostAvailable = sum.PendingRequests == 0 && costAvailable(totals.TotalTokens, sum.UnpricedTokens)
	return nil
}

func applyAccountCosts(ctx context.Context, db *sql.DB, since int64, accounts []accountRow, prices map[string]modelPrice) error {
	return applyScopedAccountCosts(ctx, db, since, accounts, prices, "codex")
}

func applyScopedAccountCosts(ctx context.Context, db *sql.DB, since int64, accounts []accountRow, prices map[string]modelPrice, scope string) error {
	rows, err := db.QueryContext(ctx, `
SELECT COALESCE(NULLIF(auth_index,''), NULLIF(auth_id,''), 'unknown') AS account_key,
model, alias, provider, service_tier,
COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)
FROM billing_reporting
WHERE requested_at >= ? AND `+usageScopeSQL(scope)+` AND (auth_index <> '' OR auth_id <> '' OR source <> '')
GROUP BY account_key, model, alias, provider, service_tier,bill_status`, since)
	if err != nil {
		return err
	}
	defer rows.Close()
	costs := map[string]costSummary{}
	for rows.Next() {
		var key string
		var row costTokenRow
		if err := rows.Scan(
			&key, &row.Model, &row.Alias, &row.Provider, &row.ServiceTier,
			&row.InputTokens, &row.OutputTokens, &row.CachedTokens, &row.CacheReadTokens, &row.CacheCreationTokens, &row.TotalTokens, &row.Status, &row.RecordedCost, &row.Count,
		); err != nil {
			return err
		}
		addCostSummary(costs, normalizeAccountAlias(key), row, prices)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range accounts {
		key := normalizeAccountAlias(accounts[i].AuthIndex)
		if key == "" {
			key = normalizeAccountAlias(firstNonEmptyString(accounts[i].AuthID, accounts[i].Source))
		}
		sum := costs[key]
		accounts[i].PendingRequests, accounts[i].LegacyUSD = sum.PendingRequests, sum.LegacyUSD
		accounts[i].CostUSD = sum.CostUSD
		accounts[i].UnpricedTokens = sum.UnpricedTokens
		accounts[i].CostAvailable = sum.PendingRequests == 0 && costAvailable(accounts[i].TotalTokens, sum.UnpricedTokens)
	}
	return nil
}

func applyProviderCosts(ctx context.Context, db *sql.DB, since int64, providers []providerRow, prices map[string]modelPrice, scope string) error {
	rows, err := db.QueryContext(ctx, `
SELECT `+cpaProviderSQL()+` AS provider_key, model, alias, provider, service_tier,
COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)
FROM billing_reporting
WHERE requested_at >= ? AND `+usageScopeSQL(scope)+`
GROUP BY provider_key, model, alias, provider, service_tier,bill_status`, since)
	if err != nil {
		return err
	}
	defer rows.Close()
	costs := map[string]costSummary{}
	for rows.Next() {
		var key string
		var row costTokenRow
		if err := rows.Scan(
			&key, &row.Model, &row.Alias, &row.Provider, &row.ServiceTier,
			&row.InputTokens, &row.OutputTokens, &row.CachedTokens, &row.CacheReadTokens, &row.CacheCreationTokens, &row.TotalTokens, &row.Status, &row.RecordedCost, &row.Count,
		); err != nil {
			return err
		}
		addCostSummary(costs, normalizeAccountAlias(key), row, prices)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range providers {
		sum := costs[normalizeAccountAlias(providers[i].Provider)]
		providers[i].PendingRequests, providers[i].LegacyUSD = sum.PendingRequests, sum.LegacyUSD
		providers[i].CostUSD = sum.CostUSD
		providers[i].UnpricedTokens = sum.UnpricedTokens
		providers[i].CostAvailable = sum.PendingRequests == 0 && costAvailable(providers[i].TotalTokens, sum.UnpricedTokens)
	}
	return nil
}

func applyKeySummaryCosts(ctx context.Context, db *sql.DB, since int64, keys []keySummaryRow, prices map[string]modelPrice) error {
	if len(keys) == 0 {
		return nil
	}
	rows, err := db.QueryContext(ctx, `
SELECT api_key, `+keyProtocolSQL()+` AS protocol_key, model, alias, provider, service_tier,
COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)
FROM billing_reporting
WHERE requested_at >= ? AND api_key <> ''
GROUP BY api_key, protocol_key, model, alias, provider, service_tier,bill_status`, since)
	if err != nil {
		return err
	}
	defer rows.Close()
	costs := map[string]costSummary{}
	for rows.Next() {
		var rawKey, protocol string
		var row costTokenRow
		if err := rows.Scan(
			&rawKey, &protocol, &row.Model, &row.Alias, &row.Provider, &row.ServiceTier,
			&row.InputTokens, &row.OutputTokens, &row.CachedTokens, &row.CacheReadTokens, &row.CacheCreationTokens, &row.TotalTokens, &row.Status, &row.RecordedCost, &row.Count,
		); err != nil {
			return err
		}
		addCostSummary(costs, keySummaryGroupKey(rawKey, protocol), row, prices)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range keys {
		sum := costs[keySummaryGroupKey(keys[i].RawKeyID, keys[i].Protocol)]
		keys[i].PendingRequests, keys[i].LegacyUSD = sum.PendingRequests, sum.LegacyUSD
		keys[i].CostUSD = sum.CostUSD
		keys[i].UnpricedTokens = sum.UnpricedTokens
		keys[i].CostAvailable = sum.PendingRequests == 0 && costAvailable(keys[i].TotalTokens, sum.UnpricedTokens)
	}
	return nil
}

func applyModelCosts(ctx context.Context, db *sql.DB, since int64, models []modelRow, prices map[string]modelPrice, scope string) error {
	rows, err := db.QueryContext(ctx, `
SELECT model, alias, `+cpaProviderSQL()+` AS provider_key, provider, service_tier,
COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cached_tokens),0),
COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(total_tokens),0),bill_status,SUM(bill_cost),SUM(request_count)
FROM billing_reporting
WHERE requested_at >= ? AND `+usageScopeSQL(scope)+`
GROUP BY model, alias, provider_key, provider, service_tier,bill_status`, since)
	if err != nil {
		return err
	}
	defer rows.Close()
	costs := map[string]costSummary{}
	for rows.Next() {
		var endpoint string
		var row costTokenRow
		if err := rows.Scan(
			&row.Model, &row.Alias, &endpoint, &row.Provider, &row.ServiceTier,
			&row.InputTokens, &row.OutputTokens, &row.CachedTokens, &row.CacheReadTokens, &row.CacheCreationTokens, &row.TotalTokens, &row.Status, &row.RecordedCost, &row.Count,
		); err != nil {
			return err
		}
		addCostSummary(costs, modelCostKey(row.Model, row.Alias, endpoint), row, prices)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range models {
		sum := costs[modelCostKey(models[i].Model, models[i].Alias, models[i].Provider)]
		models[i].CostUSD = sum.CostUSD
		models[i].UnpricedTokens = sum.UnpricedTokens
		models[i].CostAvailable = costAvailable(models[i].TotalTokens, sum.UnpricedTokens)
		endpoint := models[i].Provider
		if scope == "codex" || scope == "xai" {
			endpoint = "pool:" + scope
		}
		if err := displayModelPrice(ctx, db, &models[i], endpoint, sum); err != nil {
			return err
		}
	}
	return nil
}

func queryCostRows(ctx context.Context, db *sql.DB, query string, args ...any) ([]costTokenRow, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []costTokenRow
	for rows.Next() {
		var row costTokenRow
		if err := rows.Scan(
			&row.Model, &row.Alias, &row.Provider, &row.ServiceTier,
			&row.InputTokens, &row.OutputTokens, &row.CachedTokens, &row.CacheReadTokens, &row.CacheCreationTokens, &row.TotalTokens, &row.Status, &row.RecordedCost, &row.Count,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func summarizeCost(rows []costTokenRow, prices map[string]modelPrice) costSummary {
	var sum costSummary
	for _, row := range rows {
		addCost(&sum, row, prices)
	}
	return sum
}

func addCostSummary(costs map[string]costSummary, key string, row costTokenRow, prices map[string]modelPrice) {
	sum := costs[key]
	addCost(&sum, row, prices)
	costs[key] = sum
}

func addCost(sum *costSummary, row costTokenRow, prices map[string]modelPrice) {
	if row.Status == "priced" || row.Status == "free" || row.Status == "legacy_priced" {
		sum.CostUSD += row.RecordedCost
		if row.Status == "legacy_priced" {
			sum.LegacyUSD += row.RecordedCost
		}
		return
	}
	if row.Status == "pending" || row.Status == "missing_usage" || row.Status == "legacy_pending" {
		sum.PendingRequests += row.Count
		sum.UnpricedTokens += row.TotalTokens
		return
	}
	cost, ok := costForTokens(row, prices)
	if !ok {
		sum.PendingRequests += row.Count
		if usageTokenInputRequiresPricing(row) {
			sum.UnpricedTokens += row.TotalTokens
		}
		return
	}
	sum.CostUSD += cost
	sum.LegacyUSD += cost
}

func costForTokens(row costTokenRow, prices map[string]modelPrice) (float64, bool) {
	price, ok := legacyModelPrice(row, prices)
	if !ok {
		return 0, false
	}
	if len(price.Media) > 0 {
		return 0, false
	}
	return priceTokenCost(row, effectiveModelPriceForServiceTier(price, row.Model, row.ServiceTier)), true
}
func priceTokenCost(row costTokenRow, price modelPrice) float64 {
	inputTokens := maxInt64(row.InputTokens, 0)
	outputTokens := maxInt64(row.OutputTokens, 0)
	cache := normalizeCacheTokens(row.CachedTokens, row.CacheReadTokens, row.CacheCreationTokens)
	promptTokens := inputTokens
	if cacheTokensIncludedInInput(row.Provider, row.Model, row.TotalTokens, inputTokens, outputTokens, cache) {
		promptTokens = maxInt64(inputTokens-cache.Total, 0)
	}
	cacheReadPrice := effectiveCacheReadPrice(price)
	cacheCreationPrice := effectiveCacheCreationPrice(price)
	cost := float64(promptTokens)*price.Prompt/1_000_000.0 +
		float64(outputTokens)*price.Completion/1_000_000.0 +
		float64(cache.Read)*cacheReadPrice/1_000_000.0 +
		float64(cache.Creation)*cacheCreationPrice/1_000_000.0
	return cost
}

func resolveModelPrice(row costTokenRow, prices map[string]modelPrice) (modelPrice, bool) {
	key := normalizeModelName(row.Model)
	if key == "" {
		return modelPrice{}, false
	}
	provider := normalizeModelName(row.Provider)
	lookup := func(name string) (modelPrice, bool) {
		if price, ok := prices[provider+"/"+name]; ok {
			return price, true
		}
		price, ok := prices[name]
		return price, ok
	}
	if price, ok := lookup(key); ok {
		return price, true
	}
	// Reasoning effort is a request option, not a separate rate card. Catalog
	// entries that carry the suffix were matched exactly above.
	if base, ok := trimEffortSuffix(key); ok {
		return lookup(base)
	}
	return modelPrice{}, false
}

func trimEffortSuffix(model string) (string, bool) {
	for _, suffix := range []string{"-minimal", "-low", "-medium", "-high", "-xhigh"} {
		if base := strings.TrimSuffix(model, suffix); base != model && base != "" && !strings.HasSuffix(base, "/") {
			return base, true
		}
	}
	return "", false
}

func normalizeModelName(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func modelCostKey(model, alias, provider string) string {
	return normalizeModelName(provider) + "\x00" + normalizeModelName(model) + "\x00" + normalizeModelName(alias)
}

func usageTokenInputRequiresPricing(row costTokenRow) bool {
	return row.InputTokens > 0 || row.OutputTokens > 0 || row.CachedTokens > 0 || row.CacheReadTokens > 0 || row.CacheCreationTokens > 0
}

func costAvailable(totalTokens, unpricedTokens int64) bool {
	return totalTokens > 0 && unpricedTokens == 0
}

func fallbackPrice(value float64, fallback float64) float64 {
	if value > 0 {
		return value
	}
	return fallback
}

func effectiveCachePrice(price modelPrice) float64 {
	if price.CacheSet {
		return price.Cache
	}
	if price.CacheReadSet {
		return price.CacheRead
	}
	return price.Prompt
}

func effectiveCacheReadPrice(price modelPrice) float64 {
	if price.CacheReadSet {
		return price.CacheRead
	}
	return effectiveCachePrice(price)
}

func effectiveCacheCreationPrice(price modelPrice) float64 {
	if price.CacheCreateSet {
		return price.CacheCreation
	}
	return price.Prompt
}

func modelTierPriceFromJSON(entry map[string]any, tier string) modelTierPrice {
	var price modelTierPrice
	price.Prompt, price.PromptSet = perTokenTierPrice(entry, "input_cost_per_token_"+tier)
	price.Completion, price.CompletionSet = perTokenTierPrice(entry, "output_cost_per_token_"+tier)
	price.CacheRead, price.CacheReadSet = perTokenTierPrice(entry, "cache_read_input_token_cost_"+tier)
	price.CacheCreation, price.CacheCreateSet = perTokenTierPrice(entry, "cache_creation_input_token_cost_"+tier)
	return price
}

func perTokenTierPrice(entry map[string]any, key string) (float64, bool) {
	value, ok := firstPresentFloat(entry, key)
	if !ok {
		return 0, false
	}
	return perTokenToPerMillion(value), true
}

func effectiveModelPriceForServiceTier(price modelPrice, modelName, serviceTier string) modelPrice {
	tier := strings.ToLower(strings.TrimSpace(serviceTier))
	var override modelTierPrice
	switch tier {
	case "priority", "fast":
		override = price.Priority
	case "flex":
		override = price.Flex
	default:
		return price
	}
	multiplier := serviceTierMultiplier(modelName, serviceTier)
	basePrompt := price.Prompt
	baseCompletion := price.Completion
	baseCache := effectiveCachePrice(price)
	baseCacheRead := effectiveCacheReadPrice(price)
	baseCacheCreation := effectiveCacheCreationPrice(price)
	cacheMultiplier := multiplier
	if override.PromptSet && basePrompt > 0 {
		cacheMultiplier = override.Prompt / basePrompt
	}
	price.Prompt = tierPriceValue(override.Prompt, override.PromptSet, basePrompt, multiplier)
	price.Completion = tierPriceValue(override.Completion, override.CompletionSet, baseCompletion, multiplier)
	price.Cache = tierPriceValue(override.CacheRead, override.CacheReadSet, baseCache, cacheMultiplier)
	price.CacheRead = tierPriceValue(override.CacheRead, override.CacheReadSet, baseCacheRead, cacheMultiplier)
	price.CacheCreation = tierPriceValue(override.CacheCreation, override.CacheCreateSet, baseCacheCreation, cacheMultiplier)
	price.CacheSet = true
	price.CacheReadSet = true
	price.CacheCreateSet = true
	return price
}

func tierPriceValue(value float64, set bool, base float64, multiplier float64) float64 {
	if set {
		return value
	}
	return base * multiplier
}

func recentPriceDetail(price modelPrice) string {
	base := "$" + formatPricePerMillion(price.Prompt) + " / $" + formatPricePerMillion(price.Completion) + "/M"
	cache := effectiveCacheReadPrice(price)
	if cache > 0 && cache != price.Prompt {
		base += " cache $" + formatPricePerMillion(cache)
	}
	if price.CacheCreateSet && price.CacheCreation > 0 && price.CacheCreation != cache {
		base += " write $" + formatPricePerMillion(price.CacheCreation)
	}
	return base
}

func formatPricePerMillion(value float64) string {
	if value == math.Trunc(value) {
		return strconv.FormatInt(int64(value), 10)
	}
	formatted := strconv.FormatFloat(value, 'f', 4, 64)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	return formatted
}

func floatFromAny(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f
	default:
		return 0
	}
}

func firstPositiveFloat(values ...float64) float64 {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func perTokenToPerMillion(value float64) float64 {
	if value <= 0 {
		return 0
	}
	return value * 1_000_000.0
}

func firstPresentFloat(entry map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		if value, ok := entry[key]; ok {
			return floatFromAny(value), true
		}
	}
	return 0, false
}

func detectedPriceKey(entry map[string]any, keys ...string) string {
	for _, key := range keys {
		if _, ok := entry[key]; ok {
			return key
		}
	}
	return ""
}

func serviceTierMultiplier(modelName string, serviceTier string) float64 {
	tier := strings.ToLower(strings.TrimSpace(serviceTier))
	if tier != "priority" && tier != "fast" {
		return 1
	}
	modelName = normalizeModelName(modelName)
	switch {
	case isModelFamily(modelName, "gpt-5.5"):
		return 2.5
	case isModelFamily(modelName, "gpt-5.4-mini"):
		return 2
	case isModelFamily(modelName, "gpt-5.4"):
		return 2
	case isModelFamily(modelName, "gpt-5.3-codex"):
		return 2
	default:
		return 1
	}
}

func isModelFamily(modelName string, family string) bool {
	return modelName == family || strings.HasPrefix(modelName, family+"-")
}

func maxInt64(value, floor int64) int64 {
	if value < floor {
		return floor
	}
	return value
}

type modelRates struct {
	Schedule  string  `json:"schedule,omitempty"`
	Media     bool    `json:"media,omitempty"`
	Input     float64 `json:"input"`
	Output    float64 `json:"output"`
	CacheRead float64 `json:"cache_read"`
}

func displayModelPrice(ctx context.Context, db *sql.DB, row *modelRow, endpoint string, sum costSummary) error {
	row.PendingRequests, row.LegacyUSD, row.Endpoint = sum.PendingRequests, sum.LegacyUSD, endpoint
	route, _ := detailRoute(endpoint, row.pricingProvider)
	var status, usedRoute string
	err := db.QueryRowContext(ctx, "SELECT route,status FROM usage_bill WHERE endpoint=? AND model=? ORDER BY at DESC LIMIT 1", endpoint, normalizeModelName(row.Model)).Scan(&usedRoute, &status)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		route = usedRoute
	}
	var raw, binding string
	err = db.QueryRowContext(ctx, "SELECT price,binding FROM rate_versions WHERE endpoint=? AND model=? AND contract=1 AND starts<=unixepoch() ORDER BY starts DESC LIMIT 1", endpoint, normalizeModelName(row.Model)).Scan(&raw, &binding)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	model := row.Model
	if binding != "" {
		route, model = boundPriceIdentity(readModelPricesFromFile(), route, binding)
	}
	p, ok := exactQuote(readModelPricesFromFile(), route, model)
	if ok && p.Effective > time.Now().Unix() {
		ok = false
	}
	if err == nil && binding == "" {
		if err = json.Unmarshal([]byte(raw), &p); err != nil {
			return err
		}
		ok = true
	}
	row.PriceStatus = "pending"
	if ok {
		row.Rates = &modelRates{Schedule: p.Schedule, Media: len(p.Media) > 0 || p.Meter != nil, Input: p.Prompt, Output: p.Completion, CacheRead: effectiveCacheReadPrice(p)}
		row.PriceStatus = "priced"
		if p.Prompt == 0 && p.Completion == 0 && len(p.Media) == 0 && (p.Meter == nil || p.Meter.USD != nil && *p.Meter.USD == 0) {
			row.PriceStatus = "free"
		}
	}
	if status == "missing_usage" || (status == "pending" && sum.PendingRequests > 0) {
		row.PriceStatus = status
	}
	row.CostAvailable = sum.PendingRequests == 0 && row.Requests > 0
	return nil
}

func legacyModelPrice(row costTokenRow, prices map[string]modelPrice) (modelPrice, bool) {
	key := normalizeModelName(firstNonEmptyString(row.Model, row.Alias))
	name := key
	candidates := []string{name}
	for tail := name; strings.Contains(tail, "/"); {
		_, tail, _ = strings.Cut(tail, "/")
		candidates = append(candidates, tail)
	}
	for _, v := range candidates {
		row.Model = v
		if p, ok := resolveModelPrice(row, prices); ok {
			return p, true
		}
	}
	for _, v := range candidates {
		if len(v) > 11 {
			if _, err := time.Parse("2006-01-02", v[len(v)-10:]); err == nil && v[len(v)-11] == '-' {
				row.Model = v[:len(v)-11]
				if p, ok := resolveModelPrice(row, prices); ok {
					return p, true
				}
			}
		}
		base, suffix, ok := splitLastDash(v)
		if ok && len(suffix) >= 4 {
			if _, err := strconv.ParseUint(suffix, 10, 64); err == nil {
				row.Model = base
				if p, ok := resolveModelPrice(row, prices); ok {
					return p, true
				}
			}
		}
	}
	return modelPrice{}, false
}
func splitLastDash(s string) (string, string, bool) {
	i := strings.LastIndexByte(s, '-')
	if i < 0 {
		return "", "", false
	}
	return s[:i], s[i+1:], true
}
