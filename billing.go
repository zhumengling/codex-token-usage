package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// The original tables remain readable by the previous plugin. The key is the
// request id, or the minimum request id of a retained daily group.
const billingSchema = `
CREATE TABLE IF NOT EXISTS usage_execution_ids(execution_id TEXT PRIMARY KEY, requested_at INTEGER NOT NULL) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS usage_execution_time ON usage_execution_ids(requested_at);
CREATE TABLE IF NOT EXISTS usage_context(event_id INTEGER PRIMARY KEY, category TEXT NOT NULL, detail TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS legacy_catalog(id INTEGER PRIMARY KEY,prices BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS billing_epoch(started INTEGER NOT NULL,revision INTEGER NOT NULL);
INSERT INTO billing_epoch SELECT unixepoch(),1 WHERE NOT EXISTS(SELECT 1 FROM billing_epoch);
CREATE TABLE IF NOT EXISTS rate_versions(
 id INTEGER PRIMARY KEY, endpoint TEXT NOT NULL,model TEXT NOT NULL,route TEXT NOT NULL,
 starts INTEGER NOT NULL,price TEXT NOT NULL,contract INTEGER NOT NULL DEFAULT 0,binding TEXT NOT NULL DEFAULT '',
 UNIQUE(endpoint,model,route,contract,starts));
CREATE TABLE IF NOT EXISTS usage_bill(
 event_id INTEGER PRIMARY KEY,endpoint TEXT NOT NULL,model TEXT NOT NULL,route TEXT NOT NULL,
 at INTEGER NOT NULL,status TEXT NOT NULL,rate INTEGER NOT NULL,cost REAL NOT NULL,measurement TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS bill_model ON usage_bill(endpoint,model,at);
CREATE INDEX IF NOT EXISTS bill_pending ON usage_bill(event_id) WHERE status='pending';
CREATE VIEW IF NOT EXISTS billing_reporting AS SELECT u.*,coalesce(b.status,'legacy') AS bill_status,
 coalesce(b.cost,0) AS bill_cost,coalesce(b.rate,0) AS bill_rate
 FROM usage_reporting u LEFT JOIN usage_bill b ON b.event_id=u.id;
`

type mediaUsage struct {
	InputCharacters, OutputSeconds                                                         *int64
	TextInputTokens, ImageInputTokens, AudioInputTokens, VideoInputTokens, FileInputTokens *int64
	TextOutputTokens, ImageOutputTokens, AudioOutputTokens                                 *int64
	CachedImageTokens, CachedTextTokens, CachedAudioTokens                                 *int64
	ImageCount                                                                             *int64
}

func numericField(entry map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		v, ok := entry[key]
		if !ok {
			continue
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(stringFromNumber(v)), 64)
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0
	}
	return 0, false
}
func stringFromNumber(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatFloat(n, 'g', -1, 64)
	case int:
		return strconv.Itoa(n)
	case string:
		return n
	default:
		return ""
	}
}
func parseRateDate(s string) int64 {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, e := time.Parse(layout, s); e == nil {
			return t.Unix()
		}
	}
	return 0
}
func mediaPrices(entry map[string]any) map[string]float64 {
	var rates map[string]float64
	for key, field := range map[string]string{"image_input": "input_cost_per_image_token", "audio_input": "input_cost_per_audio_token", "image_output": "output_cost_per_image_token", "audio_output": "output_cost_per_audio_token", "characters": "input_cost_per_character", "seconds": "output_cost_per_second", "images": "output_cost_per_image", "cached_image": "cache_read_input_image_token_cost", "cached_audio": "cache_read_input_audio_token_cost"} {
		if n, ok := numericField(entry, field); ok {
			if rates == nil {
				rates = map[string]float64{}
			}
			if key != "images" && key != "characters" && key != "seconds" {
				n *= 1e6
			}
			rates[key] = n
		}
	}
	return rates
}
func catalogPrice(key string, entry map[string]any) (modelPrice, bool) {
	p, ok := modelPriceFromJSON(entry)
	if date := stringFromAny(entry["effective_from"]); date != "" && p.Effective == 0 {
		return modelPrice{}, false
	}
	p.Publisher = normalizeModelName(stringFromAny(entry["litellm_provider"]))
	if p.Publisher == "" {
		if ns, _, ok := strings.Cut(key, "/"); ok {
			p.Publisher = ns
		}
	}
	p.Source = key
	return p, ok
}
func billingRoute(base, provider string) string {
	u, _ := url.Parse(base)
	if u != nil {
		switch strings.ToLower(u.Hostname()) {
		case "openrouter.ai":
			return "openrouter"
		case "api.openai.com", "chatgpt.com":
			return "openai"
		case "api.anthropic.com":
			return "anthropic"
		case "api.xiaomimimo.com":
			return "xiaomi_mimo"
		case "api.deepseek.com":
			return "deepseek"
		case "api.x.ai":
			return "xai"
		case "generativelanguage.googleapis.com":
			return "gemini"
		}
	}
	switch normalizeModelName(provider) {
	case "codex", "openai":
		return "openai"
	case "anthropic", "claude":
		return "anthropic"
	}
	return normalizeModelName(provider)
}
func exactQuote(prices map[string]modelPrice, route, model string) (modelPrice, bool) {
	key := normalizeModelName(model)
	if key == "" {
		return modelPrice{}, false
	}
	if route == "deepseek" {
		switch key {
		case "deepseek-flash", "deepseek-v4-flash", "deepseek-v4-flash-vision-exp", "deepseek-v4.1-flash-1017":
			if p, ok := prices["deepseek/deepseek-flash"]; ok && p.Prompt == .30 && p.Completion == 1.20 && math.Abs(effectiveCacheReadPrice(p)-.006) < 1e-9 {
				p.Schedule = "deepseek-flash-2026"
				return p, true
			}
		}
	}
	if route == "openrouter" {
		p, ok := prices["openrouter/"+strings.TrimPrefix(key, "openrouter/")]
		return p, ok
	}
	if strings.HasPrefix(key, "openrouter/") {
		return modelPrice{}, false
	}
	p, ok := resolveModelPrice(costTokenRow{Model: key, Provider: route}, prices)
	// Bundled reference estimates have no confirmed effective date or source.
	if ok && p.Publisher != "" && p.Publisher != route {
		return modelPrice{}, false
	}
	if ok && p.Source == "" {
		return modelPrice{}, false
	}
	return p, ok
}

type chargeInput struct {
	At             int64
	Provider, Tier string
	Detail         usageDetail
	Total          int64
}

func charge(p modelPrice, model string, input chargeInput) (string, float64) {
	d := input.Detail
	if p.Meter != nil && p.Meter.USD != nil {
		for _, m := range d.Measurements {
			if m.Name == p.Meter.Name && m.Unit == p.Meter.Unit && m.Value != nil && *m.Value >= 0 {
				if *p.Meter.USD == 0 {
					return "free", 0
				}
				amount := *m.Value * *p.Meter.USD
				if !math.IsInf(amount, 0) && !math.IsNaN(amount) {
					return "priced", amount
				}
			}
		}
		return "missing_usage", 0
	}
	row := costTokenRow{Model: model, Provider: input.Provider, ServiceTier: input.Tier, InputTokens: d.InputTokens, OutputTokens: d.OutputTokens, CachedTokens: d.CachedTokens, CacheReadTokens: d.CacheReadTokens, CacheCreationTokens: d.CacheCreationTokens, TotalTokens: input.Total}
	tier := normalizeModelName(input.Tier)
	if p.Source != "contract" {
		switch tier {
		case "", "default", "standard", "priority", "fast", "flex":
		default:
			// Public base rates cannot establish the price of a new or unresolved tier.
			return "pending", 0
		}
	}
	if tier == "priority" || tier == "fast" || tier == "flex" {
		override := p.Priority
		if tier == "flex" {
			override = p.Flex
		}
		if (!override.PromptSet || !override.CompletionSet) && serviceTierMultiplier(model, tier) == 1 && p.Source != "contract" {
			return "pending", 0
		}
	}
	effective := p
	if p.Source != "contract" {
		effective = effectiveModelPriceForServiceTier(p, model, tier)
	}
	if p.Schedule == "deepseek-flash-2026" {
		factor, ok := deepseekFlashFactor(time.Unix(input.At, 0))
		if !ok {
			return "pending", 0
		}
		effective.Prompt *= factor
		effective.Completion *= factor
		effective.Cache *= factor
		effective.CacheRead *= factor
		effective.CacheCreation *= factor
	}
	extra := 0.0
	if len(p.Media) > 0 {
		if d.VideoInputTokens != nil && *d.VideoInputTokens > 0 || d.FileInputTokens != nil && *d.FileInputTokens > 0 {
			return "missing_usage", 0
		}
		for key, quantity := range map[string]*int64{"images": d.ImageCount, "characters": d.InputCharacters, "seconds": d.OutputSeconds} {
			if rate, ok := p.Media[key]; ok {
				if quantity == nil || *quantity < 0 {
					return "missing_usage", 0
				}
				extra += rate * float64(*quantity)
			}
		}
		// Host totals include modality tokens. Split them before applying text rates.
		for _, side := range []struct {
			total              *int64
			text, image, audio *int64
			suffix             string
		}{
			{&row.InputTokens, d.TextInputTokens, d.ImageInputTokens, d.AudioInputTokens, "input"},
			{&row.OutputTokens, d.TextOutputTokens, d.ImageOutputTokens, d.AudioOutputTokens, "output"}} {
			textCount := *side.total
			for _, part := range []struct {
				name string
				n    *int64
			}{{"image", side.image}, {"audio", side.audio}} {
				rate, quoted := p.Media[part.name+"_"+side.suffix]
				if part.n == nil {
					if quoted && (side.text == nil || *side.text != *side.total) {
						return "missing_usage", 0
					}
					continue
				}
				n := *part.n
				if n < 0 || n > textCount || n > 0 && !quoted {
					return "missing_usage", 0
				}
				textCount -= n
				if n > 0 && side.suffix == "input" && (row.CachedTokens > 0 || row.CacheReadTokens > 0) {
					cached := d.CachedImageTokens
					if part.name == "audio" {
						cached = d.CachedAudioTokens
					}
					if cached == nil || *cached < 0 || *cached > n {
						return "missing_usage", 0
					}
					cr, ok := p.Media["cached_"+part.name]
					if *cached > 0 && !ok {
						return "pending", 0
					}
					extra += float64(*cached) * cr / 1e6
					n -= *cached
					row.CachedTokens = maxInt64(row.CachedTokens-*cached, 0)
					row.CacheReadTokens = maxInt64(row.CacheReadTokens-*cached, 0)
				}
				extra += float64(n) * rate / 1e6
			}
			if side.text != nil && *side.text != textCount {
				return "missing_usage", 0
			}
			*side.total = textCount
		}
	} else if d.ImageOutputTokens != nil && *d.ImageOutputTokens > 0 || d.AudioOutputTokens != nil && *d.AudioOutputTokens > 0 {
		return "pending", 0
	}
	if input.Total > 0 && !usageTokenInputRequiresPricing(row) && len(p.Media) == 0 {
		return "missing_usage", 0
	}
	if p.InputMissing && row.InputTokens > 0 || p.OutputMissing && row.OutputTokens > 0 {
		return "pending", 0
	}
	cost := priceTokenCost(row, effective) + extra
	if effective.Prompt == 0 && effective.Completion == 0 && effectiveCacheReadPrice(effective) == 0 && effectiveCacheCreationPrice(effective) == 0 {
		free := true
		for _, r := range p.Media {
			if r > 0 {
				free = false
			}
		}
		if free {
			return "free", cost
		}
	}
	if input.Total == 0 && !usageTokenInputRequiresPricing(row) && len(p.Media) == 0 {
		return "missing_usage", 0
	}
	return "priced", cost
}

type rateVersion struct {
	ID, Starts int64
	Price      modelPrice
	Binding    string
}

func versionAt(ctx context.Context, tx *sql.Tx, endpoint, model, route string, at int64, contract bool) (rateVersion, error) {
	var v rateVersion
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT id,starts,price,binding FROM rate_versions WHERE endpoint=? AND model=? AND route=? AND contract=? AND starts<=? ORDER BY starts DESC LIMIT 1`, endpoint, model, route, contract, at).Scan(&v.ID, &v.Starts, &raw, &v.Binding)
	if err == nil {
		err = json.Unmarshal([]byte(raw), &v.Price)
	}
	return v, err
}

// A named contract binding explicitly selects the reference publisher. Automatic
// matches continue to require the current route's own quote.
func boundPriceIdentity(prices map[string]modelPrice, route, binding string) (string, string) {
	if p, ok := prices[binding]; ok && p.Publisher != "" {
		return p.Publisher, binding
	}
	return route, binding
}
func chooseVersion(ctx context.Context, tx *sql.Tx, endpoint, model, route string, at, observed int64, prices map[string]modelPrice) (rateVersion, error) {
	rule, err := versionAt(ctx, tx, endpoint, model, "", at, true)
	if err == nil {
		if rule.Binding == "" {
			return rule, nil
		}
		route, model = boundPriceIdentity(prices, route, rule.Binding)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return rateVersion{}, err
	}
	if p, ok := exactQuote(prices, route, model); ok {
		starts := p.Effective
		if starts == 0 {
			starts = observed
		}
		raw, _ := json.Marshal(p)
		var previous string
		err := tx.QueryRowContext(ctx, `SELECT price FROM rate_versions WHERE endpoint='' AND model=? AND route=? AND contract=0 AND starts<=? ORDER BY starts DESC LIMIT 1`, model, route, starts).Scan(&previous)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return rateVersion{}, err
		}
		if previous != string(raw) {
			_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO rate_versions(endpoint,model,route,starts,price) VALUES('',?,?,?,?)`, model, route, starts, string(raw))
			if err != nil {
				return rateVersion{}, err
			}
		}
	}
	return versionAt(ctx, tx, "", model, route, at, false)
}

func recordBilling(ctx context.Context, tx *sql.Tx, id int64, rec usageRecord, total int64) (bool, error) {
	var epoch int64
	if err := tx.QueryRowContext(ctx, "SELECT started FROM billing_epoch").Scan(&epoch); err != nil {
		return false, err
	}
	at := rec.RequestedAt.Unix()
	if at < epoch {
		return false, nil
	}
	entries := readProviderInventory().moduleEntries()
	var endpoint string
	if err := tx.QueryRowContext(ctx, "SELECT "+cpaProviderSQLWithEntries(entries)+" FROM usage_events WHERE id=?", id).Scan(&endpoint); err != nil {
		return false, err
	}
	if rec.Provider == "codex" && !isCodexAPIKeyUsageRecord(rec) || rec.Provider == "xai" && strings.EqualFold(rec.AuthType, "oauth") {
		endpoint = "pool:" + rec.Provider
	}
	base := rec.BaseURL
	if base == "" {
		for _, e := range entries {
			if e.Name == endpoint {
				base = e.BaseURL
				break
			}
		}
	}
	route := billingRoute(base, rec.Provider)
	if isCodexAPIKeyUsageRecord(rec) && base != "" && route == "openai" {
		u, e := url.Parse(base)
		if e != nil || !(strings.EqualFold(u.Hostname(), "api.openai.com") || strings.EqualFold(u.Hostname(), "chatgpt.com")) {
			route = normalizeModelName(endpoint)
		}
	}
	model := normalizeModelName(rec.Model)
	input := chargeInput{At: at, Provider: rec.Provider, Tier: rec.ServiceTier, Detail: rec.Detail, Total: total}
	return writeBill(ctx, tx, id, endpoint, model, route, at, epoch, input, readModelPricesFromFile())
}
func writeBill(ctx context.Context, tx *sql.Tx, id int64, endpoint, model, route string, at, epoch int64, input chargeInput, prices map[string]modelPrice) (bool, error) {
	observed := catalogObserved(epoch)
	v, err := chooseVersion(ctx, tx, endpoint, model, route, at, observed, prices)
	status, cost := "pending", 0.0
	if err == nil {
		input.At = at
		status, cost = charge(v.Price, model, input)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	raw := ""
	if status == "pending" || status == "missing_usage" {
		b, _ := json.Marshal(input)
		raw = string(b)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO usage_bill(event_id,endpoint,model,route,at,status,rate,cost,measurement) VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(event_id) DO UPDATE SET status=excluded.status,rate=excluded.rate,cost=excluded.cost,measurement=excluded.measurement`, id, endpoint, model, route, at, status, v.ID, cost, raw)
	return status == "pending", err
}

func revisitPending(ctx context.Context, db *sql.DB, endpoint, model string) error {
	prices := readModelPricesFromFile()
	if endpoint == "" && model == "" {
		if err := captureKnownPrices(ctx, db, prices); err != nil {
			return err
		}
	}
	var cursor int64
	for {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		next, err := repriceBatch(ctx, tx, cursor, endpoint, model, prices)
		if err != nil {
			tx.Rollback()
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
		if next == cursor {
			return nil
		}
		cursor = next
	}
}
func repriceBatch(ctx context.Context, tx *sql.Tx, cursor int64, endpoint, model string, prices map[string]modelPrice) (int64, error) {
	var epoch int64
	if err := tx.QueryRowContext(ctx, "SELECT started FROM billing_epoch").Scan(&epoch); err != nil {
		return cursor, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT event_id,endpoint,model,route,at,measurement FROM usage_bill WHERE status IN ('pending','missing_usage') AND event_id>? AND (?='' OR endpoint=?) AND (?='' OR model=?) ORDER BY event_id LIMIT 128`, cursor, endpoint, endpoint, model, model)
	if err != nil {
		return cursor, err
	}
	type item struct {
		id, at                      int64
		endpoint, model, route, raw string
	}
	var batch []item
	for rows.Next() {
		var i item
		if err = rows.Scan(&i.id, &i.endpoint, &i.model, &i.route, &i.at, &i.raw); err != nil {
			rows.Close()
			return cursor, err
		}
		batch = append(batch, i)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return cursor, err
	}
	for _, i := range batch {
		var input chargeInput
		if err = json.Unmarshal([]byte(i.raw), &input); err != nil {
			return cursor, err
		}
		if _, err = writeBill(ctx, tx, i.id, i.endpoint, i.model, i.route, i.at, epoch, input, prices); err != nil {
			return cursor, err
		}
		cursor = i.id
	}
	if len(batch) > 0 {
		_, err = tx.ExecContext(ctx, "UPDATE billing_epoch SET revision=revision+1")
	}
	return cursor, err
}

func settled(s string) bool { return s == "priced" || s == "free" || s == "legacy_priced" }

func captureKnownPrices(ctx context.Context, db *sql.DB, prices map[string]modelPrice) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var epoch int64
	if err = tx.QueryRowContext(ctx, "SELECT started FROM billing_epoch").Scan(&epoch); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT endpoint,model,route FROM usage_bill")
	if err != nil {
		return err
	}
	var keys [][3]string
	for rows.Next() {
		var k [3]string
		if err = rows.Scan(&k[0], &k[1], &k[2]); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, k)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, k := range keys {
		_, err = chooseVersion(ctx, tx, k[0], k[1], k[2], now, catalogObserved(epoch), prices)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE billing_epoch SET revision=revision+1"); err != nil {
		return err
	}
	return tx.Commit()
}

// https://api-docs.deepseek.com/quick_start/pricing
// Holiday dates follow the State Council's published 2026 holiday calendar.
func deepseekFlashFactor(at time.Time) (float64, bool) {
	t := at.UTC()
	h := t.Hour()
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || !(h >= 1 && h < 4 || h >= 6 && h < 10) {
		return .5, true
	}
	if t.Year() != 2026 {
		return 0, false
	}
	d := int(t.Month())*100 + t.Day()
	if d >= 101 && d <= 103 || d >= 215 && d <= 223 || d >= 404 && d <= 406 || d >= 501 && d <= 505 || d >= 619 && d <= 621 || d >= 925 && d <= 927 || d >= 1001 && d <= 1007 {
		return .5, true
	}
	return 1, true
}
