package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestTrendRetainsLatest240Buckets(t *testing.T) {
	ctx := context.Background()
	db := newProtectionTestDB(t)
	first := time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local)
	_, err := db.Exec(`WITH RECURSIVE days(n) AS (VALUES(0) UNION ALL SELECT n+1 FROM days WHERE n<242)
INSERT INTO usage_events(requested_at, provider,total_tokens) SELECT ?+n*86400,'vendor',1 FROM days`, first.Unix())
	if err != nil {
		t.Fatal(err)
	}
	trend, coverage, err := queryTrend(ctx, db, 0, "all", "other")
	if err != nil || len(trend) != 240 || !coverage.Truncated || coverage.Start != first.AddDate(0, 0, 3).Format("2006-01-02") || coverage.End != first.AddDate(0, 0, 242).Format("2006-01-02") {
		t.Fatalf("trend length %d coverage %+v err %v", len(trend), coverage, err)
	}
	totals, err := queryOneTotals(ctx, db, 0, "other")
	if err != nil || totals.Requests != 243 {
		t.Fatalf("full totals %+v err %v", totals, err)
	}
}

func TestRetainUsageOnDatabaseCopy(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	db, _, err := s.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, 11, 29, 12, 0, 0, 0, time.Local)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	entry := providerConfigEntry{Provider: "Codex", Name: "Codex · Archive", AuthID: "codex:apikey:fixture"}
	entries := []providerConfigEntry{entry}
	record := usageRecord{Provider: "codex", AuthType: "apikey", AuthID: entry.AuthID, Model: "priced",
		Latency: int64(15 * time.Second), TTFT: int64(4 * time.Second),
		Detail: usageDetail{InputTokens: 10, OutputTokens: 3, ReasoningTokens: 1, CacheReadTokens: 2, CacheCreationTokens: 1, TotalTokens: 13}}
	for i, at := range []time.Time{month.Add(-time.Second), month, month.Add(time.Hour), month.Add(2 * time.Hour), now} {
		event := record
		event.RequestedAt = at
		switch i {
		case 1:
			event.ResponseHeaders = map[string][]string{"x-codex-primary-used-percent": {"0"}, "x-codex-primary-reset-after-seconds": {"60"}}
		case 2:
			event.TTFT, event.Latency = 0, int64(2*time.Second)
		case 3:
			event.Model, event.Failed, event.Failure.StatusCode = "unpriced", true, 429
			event.ResponseHeaders = map[string][]string{"x-codex-secondary-used-percent": {"100"}}
		}
		if err := s.recordUsage(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	// Make an independent snapshot including committed WAL frames and run the migration only there.
	path := filepath.Join(t.TempDir(), "archive.db")
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		t.Fatal(err)
	}
	copyDB, err := openSQLiteDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer copyDB.Close()
	// Reproduce the schema present before daily archives were introduced.
	if _, err := copyDB.ExecContext(ctx, "DROP VIEW usage_reporting; DROP TABLE usage_daily; DROP TABLE credential_quota_history"); err != nil {
		t.Fatal(err)
	}
	if err := initializeSQLiteStore(ctx, copyDB); err != nil {
		t.Fatal(err)
	}
	prices := map[string]modelPrice{"priced": {Prompt: 1e6, Completion: 2e6, CacheRead: 1e5, CacheReadSet: true, CacheCreation: 2e5, CacheCreateSet: true}}
	budget := providerBudgetConfig{Budgets: map[string]float64{entry.Name: 100}}
	report := func(database *sql.DB) providerReport {
		t.Helper()
		r, err := queryProviderReport(ctx, database, entry.Name, "all", 1, 1, now, entries, prices, budget)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	totals := func(database *sql.DB) totalsRow {
		t.Helper()
		r, err := queryOneTotals(ctx, database, 0, "all")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	count := func(database *sql.DB, table string) int {
		t.Helper()
		var n int
		if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := report(db)
	want := totals(db)
	if want.Requests != 5 || want.Failed != 1 || want.RateLimited != 1 || want.TotalTokens != 65 || want.CacheReadTokens != 10 || want.CacheCreationTokens != 5 || want.SlowRequests == 0 || before.Budget.UnpricedTokens != 13 || before.Budget.CostUSD <= 0 || before.Budget.CostUSD >= before.Totals.CostUSD {
		t.Fatalf("unexpected fixture totals %+v budget %+v", want, before.Budget)
	}
	if _, err := copyDB.ExecContext(ctx, "CREATE TRIGGER interrupt_cleanup BEFORE DELETE ON usage_events BEGIN SELECT RAISE(ABORT,'interrupted'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := retainUsage(ctx, copyDB, now, 7, 90); err == nil {
		t.Fatal("expected cleanup interruption")
	}
	if count(copyDB, "usage_events") != 5 || count(copyDB, "usage_daily") != 0 || count(copyDB, "credential_quota_history") != 0 {
		t.Fatal("interrupted transaction left partial changes")
	}
	if _, err := copyDB.ExecContext(ctx, "DROP TRIGGER interrupt_cleanup"); err != nil {
		t.Fatal(err)
	}
	for _, deleted := range []int64{4, 0} {
		n, err := retainUsage(ctx, copyDB, now, 7, 90)
		if err != nil || n != deleted {
			t.Fatalf("deleted %d want %d, err %v", n, deleted, err)
		}
	}
	after := report(copyDB)
	if len(after.Recent) != 1 || len(before.Recent) != 5 || count(copyDB, "usage_daily") != 3 {
		t.Fatal("unexpected retained details or daily groups")
	}
	before.Recent, after.Recent = nil, nil
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(want, totals(copyDB)) {
		t.Fatalf("reports before %+v after %+v, totals before %+v after %+v", before, after, want, totals(copyDB))
	}
	for _, offset := range []int{0, 91} {
		if offset > 0 {
			if _, err := retainUsage(ctx, copyDB, now.AddDate(0, 0, offset), 7, 90); err != nil {
				t.Fatal(err)
			}
			if count(copyDB, "usage_daily") != 0 || count(copyDB, "usage_events") != 0 {
				t.Fatal("rows outside retention")
			}
		}
		qs, err := queryProviderQuotas(ctx, copyDB, entries)
		if err != nil || len(qs) != 1 {
			t.Fatalf("quota %+v: %v", qs, err)
		}
		q := qs[0]
		if q.Primary == nil || q.Primary.UsedPercent != 0 || q.Primary.ObservedAt != month.Unix() || q.Primary.ExpiresAt != month.Unix()+60 || q.PrimaryStatus != "expired" || q.Secondary == nil || q.Secondary.UsedPercent != 100 || q.Secondary.ObservedAt != month.Add(2*time.Hour).Unix() {
			t.Fatalf("archived quota %+v", q)
		}
	}
}
