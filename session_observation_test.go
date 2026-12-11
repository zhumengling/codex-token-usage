package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestCodexSessionObservation(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	db, _, err := store.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rec := usageRecord{SessionID: "private-session", AuthType: "oauth", AuthID: "one.json", Provider: "codex", APIKey: "private-caller", Failed: true, Failure: usageFailure{StatusCode: 502, Body: `{"response":{"error":{"code":"server_is_overloaded","message":"private-message"}}}`}}
	send := func() executionDetail {
		t.Helper()
		if err := store.recordUsage(ctx, rec); err != nil {
			t.Fatal(err)
		}
		var raw string
		if err := db.QueryRow("SELECT detail FROM usage_context ORDER BY event_id DESC LIMIT 1").Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(raw, "private-") || strings.Contains(raw, "one.json") {
			t.Fatal("raw identity or message in execution context")
		}
		var detail executionDetail
		if err := json.Unmarshal([]byte(raw), &detail); err != nil {
			t.Fatal(err)
		}
		return detail
	}
	first := send()
	rec.AuthID = "two.json"
	second := send()
	if first.SessionRef == "" || first.SessionRef != second.SessionRef || first.CredentialRef == "" || first.CredentialRef == second.CredentialRef || first.UpstreamCode != "server_is_overloaded" {
		t.Fatal("session attribution mismatch")
	}
	rec.APIKey = "another-caller"
	if send().SessionRef == first.SessionRef {
		t.Fatal("different callers shared an observation")
	}
	rec.SessionID = ""
	if send().SessionRef != "" {
		t.Fatal("missing session was synthesized")
	}
	rec.AuthType = "apikey"
	rec.SessionID = "private-session"
	if detail := send(); detail.SessionRef != "" || detail.UpstreamCode != "" {
		t.Fatal("external key treated as an OAuth account")
	}
	if got := codexObservedCode(`{"code":"server_is_overloaded"}`); got != "server_is_overloaded" {
		t.Fatal(got)
	}
	if got := codexObservedCode(`{"error":{"message":"server_is_overloaded"}}`); got != "" {
		t.Fatal("classified free text")
	}
}

func TestCodexPickUsesCanonicalSessionAndCaller(t *testing.T) {
	req := affinityTestRequest("")
	req.Options.Metadata = map[string]any{"canonical_session_id": "thread:fixture", "caller_scope": "a"}
	key := schedulerAffinityKey(req, "codex")
	req.Options.Headers = map[string][]string{"Session-Id": {"alias"}}
	if key == "" || schedulerAffinityKey(req, "codex") != key {
		t.Fatal("canonical identity not used")
	}
	req.Options.Metadata["caller_scope"] = "b"
	if schedulerAffinityKey(req, "codex") == key {
		t.Fatal("caller isolation missing")
	}
	req.Options.Metadata = nil
	req.Options.Headers = map[string][]string{"X-Client-Request-Id": {"single-request"}}
	if schedulerAffinityKey(req, "codex") == "" {
		t.Fatal("legacy pi session fallback missing")
	}
}
