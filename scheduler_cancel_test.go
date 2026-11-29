package main

import (
	"context"
	"errors"
	"testing"
)

func TestCancellationReleasesOnlyMatchingReservation(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	db, _, err := store.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg := defaultPluginConfig()
	cfg.AccountProtectionEnabled = true
	cfg.AccountProtectionFreeConcurrency = 4
	pick := func(id string) error {
		_, err := store.pickProtectedAuth(ctx, db, []schedulerAuthCandidate{protectionTestCandidate("fixture", "free", 1)}, cfg, "cancel-test", "", id)
		return err
	}
	for _, id := range []string{"first", "second"} {
		if err := pick(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.cancelSelection(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	if err := releaseProtectionReservation(ctx, db, usageRecord{Provider: "codex", SelectionID: "second"}); err != nil {
		t.Fatal(err)
	}
	if err := store.cancelSelection(ctx, "early"); err != nil {
		t.Fatal(err)
	}
	if err := pick("early"); !errors.Is(err, context.Canceled) {
		t.Fatalf("early cancellation: %v", err)
	}
	var id string
	if err := db.QueryRow("SELECT selection_id FROM scheduler_selections JOIN account_protection_reservations ON reservation_id=id").Scan(&id); err != nil || id != "first" {
		t.Fatalf("surviving reservation %q: %v", id, err)
	}
	if err := releaseProtectionReservation(ctx, db, usageRecord{Provider: "codex", SelectionID: "first"}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM account_protection_reservations").Scan(&count); err != nil || count != 0 {
		t.Fatalf("reservation count %d: %v", count, err)
	}
}
