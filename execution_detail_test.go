package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDeliveryBillingAndFailureHistory(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	db, _, err := s.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	// Keep the fixture in the current calendar month for the first budget query.
	at := now
	if _, err = db.Exec("UPDATE billing_epoch SET started=?", at.Add(-time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	unit, qty, zero := 2.0, 1.25, 0.0
	record := usageRecord{RequestID: "exec-1", Provider: "mimo", Model: "routed", ResponseModel: "served", Alias: "client", ServiceTier: "auto", EffectiveServiceTier: "priority", ResponseServiceTier: "default", RequestedAt: at, Stream: true, TTFT: int64(time.Millisecond), Failed: true, Failure: usageFailure{StatusCode: 499}, Detail: usageDetail{InputTokens: 5, TotalTokens: 5, Measurements: []usageMeasurement{{"media:duration", &qty, "seconds"}, {"media:credits", &zero, "credits"}}}}
	send := func(r usageRecord) {
		t.Helper()
		if err := s.recordUsage(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() { errs <- s.recordUsage(ctx, record) }()
	}
	for i := 0; i < 4; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	for i, status := range []int{0, 503, 599, 599} {
		r := record
		r.RequestID = []string{"exec-2", "exec-3", "exec-4", "exec-5"}[i]
		r.Failure.StatusCode = status
		r.Detail.Measurements = nil
		send(r)
	}
	// Simulate an existing 0.1.55 event whose 599 has no provenance.
	if _, err = db.Exec("DELETE FROM usage_context WHERE event_id=(SELECT max(id) FROM usage_events)"); err != nil {
		t.Fatal(err)
	}
	report := func(asof time.Time) providerReport {
		r, err := queryProviderReport(ctx, db, "mimo", "all", 1, 1, asof, nil, nil, providerBudgetConfig{})
		if err != nil {
			t.Fatal(err)
		}
		if r.Totals.Requests != 5 || r.Statuses["cancelled"] != 1 || r.Statuses["unknown"] != 1 || r.Statuses["5xx"] != 2 || r.Statuses["legacy_599"] != 1 {
			t.Fatalf("report %+v %+v", r.Totals, r.Statuses)
		}
		return r
	}
	first := report(now)
	if first.Totals.PendingRequests != 5 || len(first.Pending) != 1 || first.Pending[0].Tokens != 25 {
		t.Fatal(first.Pending)
	}
	meter := modelPrice{Source: "contract", Meter: &meterPrice{"media:duration", "seconds", &unit}}
	raw, _ := json.Marshal(meter)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	add := "INSERT INTO rate_versions(endpoint,model,route,starts,price,contract) VALUES('mimo','served','',?,?,1)"
	if _, err = tx.Exec(add, at.Unix(), string(raw)); err != nil {
		t.Fatal(err)
	}
	n, err := previewBackfill(ctx, tx, "mimo", "served", at.Unix())
	if err != nil || n != 1 {
		t.Fatalf("preview %d %v", n, err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if report(now).Totals.PendingRequests != 5 {
		t.Fatal("preview changed bills")
	}
	if _, err = db.Exec(add, at.Unix(), string(raw)); err != nil {
		t.Fatal(err)
	}
	if err = revisitPending(ctx, db, "mimo", "served"); err != nil {
		t.Fatal(err)
	}
	r := report(now)
	if r.Totals.CostUSD != 2.5 || r.Totals.PendingRequests != 4 || len(r.Pending) != 1 || r.Pending[0].Reason != "failed_missing_usage" || r.Budget.CostUSD != 2.5 {
		t.Fatalf("bills %+v %+v %+v", r.Totals, r.Pending, r.Budget)
	}
	for _, row := range r.Recent {
		if row.FailureCategory == "cancelled" && (row.Execution == nil || !row.Execution.AfterFirstToken || row.Execution.RoutedModel != "routed" || row.Model != "served" || row.ServiceTier != "default" || row.Execution.OutboundTier != "priority" || row.Execution.RequestedTier != "auto") {
			t.Fatal(row)
		}
	}
	rows, _, err := exportLogRecords(ctx, db, logExportFilter{Window: "all", Scope: "providers", Status: "cancelled"}, nil)
	if err != nil || len(rows) != 1 || rows[0]["cost_usd"] != "2.500000" || !strings.Contains(rows[0]["measurements"], "credits") || rows[0]["after_first_token"] != "true" {
		t.Fatal(rows, err)
	}
	if _, err = retainUsage(ctx, db, now.AddDate(0, 0, 3), 1, 90); err != nil {
		t.Fatal(err)
	}
	send(record)
	r = report(now)
	if r.Totals.CostUSD != 2.5 || len(r.Recent) != 0 || r.Totals.PendingRequests != 4 {
		t.Fatal(r.Totals)
	}
}

func TestExplicitUnitQuote(t *testing.T) {
	price, zero, part := 4.0, 0.0, 0.125
	p := modelPrice{Meter: &meterPrice{"p:credits", "credits", &price}}
	for _, tc := range []struct {
		qty          *float64
		unit, status string
		cost         float64
	}{
		{nil, "credits", "missing_usage", 0}, {&zero, "credits", "priced", 0}, {&part, "credits", "priced", 0.5}, {&part, "seconds", "missing_usage", 0},
	} {
		status, cost := charge(p, "model", chargeInput{Detail: usageDetail{Measurements: []usageMeasurement{{"p:credits", tc.qty, tc.unit}}}})
		if status != tc.status || cost != tc.cost {
			t.Fatal(status, cost)
		}
	}
}

func TestSchedulerExclusionAndProtectedWeights(t *testing.T) {
	all := []schedulerAuthCandidate{{ID: "blocked"}, {ID: "A", Attributes: map[string]string{"weight": "3"}}, {ID: "B", Attributes: map[string]string{"weight": "1"}}, {ID: "off", Attributes: map[string]string{"weight": "0"}}}
	delegated := delegateFiltered(all, all[1:])
	if delegated.Handled || len(delegated.ExcludeCandidates) != 1 || delegated.ExcludeCandidates[0] != "blocked" {
		t.Fatal(delegated)
	}
	states := make([]protectionCandidate, 0, 3)
	for _, c := range all[1:] {
		states = append(states, protectionCandidate{Candidate: c, AuthID: c.ID, Limit: 3})
	}
	counts := map[string]int{}
	for i := 0; i < 8; i++ {
		s, ok := chooseProtectedCandidateWithStrategy(states, "test-weights", "", cpaSchedulerWeighted)
		if !ok {
			t.Fatal("no candidate")
		}
		counts[s.AuthID]++
	}
	if counts["A"] != 6 || counts["B"] != 2 || counts["off"] != 0 {
		t.Fatal(counts)
	}
}

func TestQuoteSourceAndResolvedTier(t *testing.T) {
	prices := map[string]modelPrice{"served": {Source: "vendor/served", Publisher: "vendor", Prompt: 2}}
	if _, ok := exactQuote(prices, "private", "served"); ok {
		t.Fatal("applied a vendor quote to a private route")
	}
	route, model := boundPriceIdentity(prices, "private", "served")
	price, ok := exactQuote(prices, route, model)
	if !ok {
		t.Fatal("explicit binding did not resolve")
	}
	input := chargeInput{Tier: "future-tier", Total: 1000000, Detail: usageDetail{InputTokens: 1000000}}
	if status, _ := charge(price, model, input); status != "pending" {
		t.Fatal(status)
	}
	price.Source = "contract"
	if status, cost := charge(price, model, input); status != "priced" || cost != 2 {
		t.Fatal(status, cost)
	}
}
