package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestBillingDatesArchiveAndPending(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	db, _, err := s.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	old := now.AddDate(0, 0, -40)
	second := old.Add(time.Hour)
	catalog := filepath.Join(t.TempDir(), "prices")
	t.Setenv("CPA_MODEL_PRICE_FILE", catalog)
	publish := func(rate int, from time.Time) {
		raw := fmt.Sprintf(`{"new-model":{"prompt":%d,"completion":1,"effective_from":%q}}`, rate, from.UTC().Format(time.RFC3339))
		if err := os.WriteFile(catalog+".new", []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(catalog+".new", catalog); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec("UPDATE billing_epoch SET started=?", old.Add(-time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	event := func(at time.Time) {
		t.Helper()
		if err := s.recordUsage(ctx, usageRecord{Provider: "fixture", Model: "new-model", RequestedAt: at, Detail: usageDetail{InputTokens: 1000000, TotalTokens: 1000000}}); err != nil {
			t.Fatal(err)
		}
	}
	event(old)
	event(second)
	event(second.Add(time.Minute))
	publish(2, second)
	if err = revisitPending(ctx, db, "", ""); err != nil {
		t.Fatal(err)
	}
	totals := func(want float64, pending int64) {
		t.Helper()
		r, e := queryProviderReport(ctx, db, "fixture", "all", 1, 1, now, nil, nil, providerBudgetConfig{})
		if e != nil || r.Totals.CostUSD != want || r.Totals.PendingRequests != pending {
			t.Fatalf("got %+v, %v", r.Totals, e)
		}
	}
	totals(4, 1)
	if _, err = retainUsage(ctx, db, now, 30, 90); err != nil {
		t.Fatal(err)
	}
	totals(4, 1)
	publish(1, old)
	if err = revisitPending(ctx, db, "", ""); err != nil {
		t.Fatal(err)
	}
	totals(5, 0)
	publish(3, now.Add(-time.Hour))
	event(now)
	totals(8, 0)
	if _, err = retainUsage(ctx, db, now, 30, 90); err != nil {
		t.Fatal(err)
	}
	totals(8, 0)
}

func TestMediaChargeAndEndpointRates(t *testing.T) {
	q := int64(3)
	p := modelPrice{Source: "catalog", Media: map[string]float64{"images": .06}}
	status, cost := charge(p, "image", chargeInput{})
	if status != "missing_usage" || cost != 0 {
		t.Fatal(status, cost)
	}
	input := chargeInput{Detail: usageDetail{mediaUsage: mediaUsage{ImageCount: &q}}}
	if status, cost = charge(p, "image", input); status != "priced" || math.Abs(cost-.18) > 1e-8 {
		t.Fatal(status, cost)
	}
	q = 0
	if status, cost = charge(p, "image", input); status != "priced" || cost != 0 {
		t.Fatal(status, cost)
	}
	if status, _ = charge(modelPrice{Source: "free"}, "free", chargeInput{}); status != "free" {
		t.Fatal(status)
	}
	ctx := context.Background()
	s := newTestStore(t)
	db, _, err := s.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	raw, _ := json.Marshal(modelPrice{Source: "contract", Prompt: 3, Completion: 5})
	_, err = tx.Exec("INSERT INTO rate_versions(endpoint,model,route,starts,price,contract) VALUES('a','model','',1,?,1)", string(raw))
	if err != nil {
		t.Fatal(err)
	}
	prices := map[string]modelPrice{"model": {Source: "publisher", Prompt: 7}, "openrouter/model": {Source: "OpenRouter", Prompt: 11}}
	for _, tc := range []struct {
		ep, route string
		want      float64
	}{{"a", "openrouter", 3}, {"b", "openrouter", 11}, {"b", "openai", 7}} {
		v, e := chooseVersion(ctx, tx, tc.ep, "model", tc.route, 2, 1, prices)
		if e != nil || v.Price.Prompt != tc.want {
			t.Fatal(tc, v, e)
		}
	}
	if _, e := chooseVersion(ctx, tx, "b", "other", "openrouter", 2, 1, prices); e != sql.ErrNoRows {
		t.Fatal(e)
	}
}

func TestCatalogMissDownloadCoalesced(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{})
	finish := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-finish
		w.WriteHeader(503)
	}))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "catalog")
	t.Setenv("CPA_MODEL_PRICE_FILE", file)
	if err := os.WriteFile(file, []byte("last good"), 0600); err != nil {
		t.Fatal(err)
	}
	m := modelPriceUpdateManager{ctx: context.Background(), cfg: pluginConfig{ModelPriceAutoUpdateEnabled: true, ModelPriceUpdateURL: server.URL, ModelPriceUpdateIntervalHours: 6, ModelPriceUpdateTimeoutSeconds: 3}}
	m.ensureFresh()
	m.schedule(true)
	<-started
	for i := 0; i < 30; i++ {
		m.schedule(true)
	}
	close(finish)
	for deadline := time.Now().Add(time.Second); ; {
		m.mu.Lock()
		running := m.running
		m.mu.Unlock()
		if !running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("download did not finish")
		}
		time.Sleep(time.Millisecond)
	}
	m.schedule(true)
	raw, _ := os.ReadFile(file)
	if calls.Load() != 1 || string(raw) != "last good" {
		t.Fatal(calls.Load())
	}
}

func TestDeploymentSnapshotAccounting(t *testing.T) {
	path := os.Getenv("CPA_TEST_BILLING_COPY")
	if path == "" {
		t.Skip("requires deployment snapshot copy")
	}
	ctx := context.Background()
	db, err := openSQLiteDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = initializeSQLiteStore(ctx, db); err != nil {
		t.Fatal(err)
	}
	prices, err := loadLegacyCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	check := func() (float64, int64, int64) {
		var total float64
		var pending, requests int64
		for _, e := range readProviderInventory().moduleEntries() {
			r, err := queryProviderReport(ctx, db, e.Name, "all", 1, 1, now, readProviderInventory().moduleEntries(), prices, providerBudgetConfig{Budgets: map[string]float64{e.Name: 1}}, reportFilter{module: true})
			if err != nil {
				t.Fatal(err)
			}
			total += r.Totals.CostUSD + r.Budget.CostUSD
			pending += r.Totals.PendingRequests + r.Budget.PendingRequests
			requests += r.Totals.Requests
		}
		return total, pending, requests
	}
	a, b, c := check()
	if c == 0 {
		t.Fatal("snapshot has no attributable requests")
	}
	if _, err = retainUsage(ctx, db, now, 1, 36500); err != nil {
		t.Fatal(err)
	}
	x, y, z := check()
	if math.Abs(a-x) > 0.000001 || b != y || c != z {
		t.Fatalf("archive reconciliation delta USD %.8f pending %d requests %d", a-x, b-y, c-z)
	}
	t.Logf("snapshot totals matched across archive for %d endpoint requests", c)
}

func TestDeepSeekPublisherBilling(t *testing.T) {
	prices := map[string]modelPrice{"deepseek/deepseek-flash": {Source: "deepseek/deepseek-flash", Prompt: .30, Completion: 1.20, CacheRead: .006, CacheReadSet: true}}
	p, ok := exactQuote(prices, "deepseek", "deepseek-v4-flash")
	if !ok || p.Schedule == "" {
		t.Fatal(p)
	}
	for _, v := range []struct {
		at   string
		want float64
	}{{"2026-11-30T01:00:00Z", .30}, {"2026-11-30T04:00:00Z", .15}, {"2026-11-29T01:00:00Z", .15}, {"2026-10-01T02:00:00Z", .15}} {
		status, cost := charge(p, "deepseek-v4-flash", chargeInput{At: parseRateDate(v.at), Detail: usageDetail{InputTokens: 1000000}, Total: 1000000})
		if status != "priced" || cost != v.want {
			t.Fatal(v, status, cost)
		}
	}
	if _, ok := exactQuote(prices, "private", "deepseek-v4-flash"); ok {
		t.Fatal("direct-only tariff used on gateway")
	}
	if billingRoute("https://api.xiaomimimo.com/v1", "OpenAI") != "xiaomi_mimo" {
		t.Fatal("MiMo origin")
	}
}
