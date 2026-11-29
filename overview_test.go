package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOverviewFilesFollowDiskInventory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CPA_AUTH_DIR", dir)
	put := func(name, doc string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(doc), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("g.json", `{"type":"gemini","access_token":"fixture-secret"}`)
	put("key.json", `{"provider":"codex","auth_type":"api_key"}`)
	previous := hostAuthCaller
	t.Cleanup(func() { hostAuthCaller = previous })
	hostAuthCaller = func(string, any) (json.RawMessage, error) {
		return json.RawMessage(`{"files":[{"provider":"gemini","name":"g.json","disabled":true},{"provider":"gemini","name":"virtual.json","runtime_only":true}]}`), nil
	}
	files, status, ok := readPoolFiles()
	pools := poolModules(files)
	if status != "ok" || !ok || len(pools) != 1 || pools[0].Name != "gemini" || pools[0].States["disabled"] != 1 {
		t.Fatalf("unexpected inventory %+v, %s %v", pools, status, ok)
	}
	hostAuthCaller = func(string, any) (json.RawMessage, error) { return nil, errors.New("unavailable") }
	files, _, ok = readPoolFiles()
	if ok || len(files) != 1 || files[0].State != "unknown" {
		t.Fatal(files, ok)
	}
	if err := os.Remove(filepath.Join(dir, "g.json")); err != nil {
		t.Fatal(err)
	}
	files, _, _ = readPoolFiles()
	if len(files) != 0 {
		t.Fatal("deleted pool retained")
	}
	put("bad.json", "{")
	_, status, _ = readPoolFiles()
	if status != "partial" {
		t.Fatal(status)
	}
}

func TestOverviewEndpointTraffic(t *testing.T) {
	inv := parseProviderInventory([]byte(`api-keys:
  codex:
    - {name: Multiple, base-url: 'https://example.test', keys: [{api-key: fixture-a}, {api-key: fixture-b}]}
    - {name: Paused, base-url: 'https://disabled.test', disabled: true}
  gemini:
    - {name: Gemini, keys: [{api-key: fixture-g}]}
`))
	entries := inv.moduleEntries()
	store := newTestStore(t)
	now := time.Now()
	ctx := context.Background()
	record := func(provider, authType, authID, source string, stamp time.Time) {
		t.Helper()
		if err := store.recordUsage(ctx, usageRecord{Provider: provider, AuthType: authType, AuthID: authID, Source: source, RequestedAt: stamp, Model: "test", Detail: usageDetail{TotalTokens: 1}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, entry := range entries {
		if entry.Name == "Codex · Multiple" {
			record("codex", "apikey", entry.AuthID, "", now)
		}
	}
	record("gemini", "oauth", "g.json", "g.json", now)
	record("gemini", "apikey", "", "fixture-g", now.Add(-48*time.Hour))
	db, _, err := store.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mods, err := endpointModules(ctx, db, inv, now.Add(-24*time.Hour).Unix())
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 3 {
		t.Fatalf("%+v", mods)
	}
	if mods[0].Requests != 2 || mods[0].Name != "Codex · Multiple" || !mods[1].Disabled || mods[2].Requests != 0 || mods[2].Last == 0 {
		t.Fatal(*mods[0], *mods[1], *mods[2])
	}
	report, err := queryProviderReport(ctx, db, mods[0].Name, "24h", 1, 1, now, entries, nil, providerBudgetConfig{}, reportFilter{module: true})
	if err != nil || report.Metrics == nil || report.Metrics.Requests != 2 || len(report.Recent) != 2 {
		t.Fatal(report.Metrics, err)
	}
	payload, _ := json.Marshal(mods)
	if strings.Contains(string(payload), "fixture-") {
		t.Fatal("private data in overview")
	}
	empty, err := endpointModules(ctx, db, providerConfigInventory{}, 0)
	if err != nil || len(empty) != 0 {
		t.Fatal("removed endpoints retained", err)
	}
}

func TestEndpointFamiliesUseConfiguredIntegration(t *testing.T) {
	inv := parseProviderInventory([]byte(`api-keys:
  openai-compatibility:
    - {name: SharedEndpoint, base-url: 'https://example.test/v1'}
    - {name: a6 ds flash, base-url: 'https://flash.test/v1'}
  xai:
    - {name: SharedEndpoint, keys: [{api-key: test-xai}]}
  interactions:
    - {name: GoogleAPI, keys: [{api-key: test-interactions}]}
  gemini:
    - {name: GeminiAPI, keys: [{api-key: test-interactions}]}
  meta:
    - {name: Muse, keys: [{api-key: test-meta}]}
  codex:
    - {name: Code, base-url: 'https://code.test/v1', keys: [{api-key: test-code}]}
`))
	ctx := context.Background()
	store := newTestStore(t)
	now := time.Now()
	for _, rec := range []usageRecord{
		{Provider: "xai", AuthType: "apikey", Source: "test-xai"},
		{Provider: "xai", AuthType: "oauth", AuthID: "pool.json"},
		{Provider: "gemini-interactions", AuthType: "apikey", Source: "test-interactions"},
		{Provider: "openai-compatible-SharedEndpoint", AuthType: "apikey"},
	} {
		rec.RequestedAt = now
		if err := store.recordUsage(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	db, _, err := store.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mods, err := endpointModules(ctx, db, inv, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"SharedEndpoint": "OpenAI", "a6 ds flash": "OpenAI", "SharedEndpoint · xAI": "xAI", "GoogleAPI": "Gemini Interactions", "GeminiAPI": "Gemini", "Muse": "Meta", "Codex · Code": "Codex"}
	counts := map[string]int64{"SharedEndpoint": 1, "SharedEndpoint · xAI": 1, "GoogleAPI": 1}
	if len(mods) != len(want) {
		t.Fatalf("unexpected module count %d", len(mods))
	}
	for _, m := range mods {
		if m.Family != want[m.Name] || m.Requests != counts[m.Name] {
			t.Fatalf("misclassified endpoint %+v", m)
		}
		if m.Family == "xAI" && m.Label != "SharedEndpoint" {
			t.Fatalf("lost configured label: %+v", m)
		}
	}
}
