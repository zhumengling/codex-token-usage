package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseCPASchedulerStrategy(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want cpaSchedulerStrategy
	}{
		{name: "fill first", raw: "routing:\n  strategy: fill-first\n", want: cpaSchedulerFillFirst},
		{name: "inline routing", raw: "routing: {strategy: fill-first, session-affinity: true}\n", want: cpaSchedulerFillFirst},
		{name: "weighted alias", raw: "routing:\n  strategy: wrr\n", want: cpaSchedulerWeighted},
		{name: "fill alias", raw: "routing:\n  strategy: ff\n", want: cpaSchedulerFillFirst},
		{name: "round robin", raw: "routing:\n  strategy: round-robin\n", want: cpaSchedulerRoundRobin},
		{name: "quoted with comment", raw: "routing:\n  strategy: 'fill-first' # configured by CPA\n", want: cpaSchedulerFillFirst},
		{name: "flat compatibility", raw: "routing.strategy: fill_first\n", want: cpaSchedulerFillFirst},
		{name: "unknown fallback", raw: "routing:\n  strategy: custom\n", want: cpaSchedulerRoundRobin},
		{name: "missing fallback", raw: "port: 8317\n", want: cpaSchedulerRoundRobin},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parseCPASchedulerStrategy(test.raw); got != test.want {
				t.Fatalf("strategy=%q, want %q", got, test.want)
			}
		})
	}
}

func TestCurrentCPASchedulerStrategyReloadsConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("CPA_CONFIG_PATH", path)
	resetCPASchedulerStrategyCache()
	t.Cleanup(resetCPASchedulerStrategyCache)
	if err := os.WriteFile(path, []byte("routing:\n  strategy: fill-first\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := currentCPASchedulerStrategy(); got != cpaSchedulerFillFirst {
		t.Fatalf("initial strategy=%q, want fill-first", got)
	}
	if err := os.WriteFile(path, []byte("routing:\n  strategy: round-robin\n"), 0600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	if got := currentCPASchedulerStrategy(); got != cpaSchedulerRoundRobin {
		t.Fatalf("reloaded strategy=%q, want round-robin", got)
	}
}

func TestSchedulerSelectionFollowsCPAStrategy(t *testing.T) {
	resetSchedulerSelectionState(t)
	candidates := []schedulerAuthCandidate{
		{ID: "z", Provider: "codex", Priority: 1},
		{ID: "a", Provider: "codex", Priority: 1},
	}
	if first := pickSchedulerCandidateByStrategy("fill", cpaSchedulerFillFirst, candidates); first.ID != "a" {
		t.Fatalf("fill-first first=%q, want a", first.ID)
	}
	if second := pickSchedulerCandidateByStrategy("fill", cpaSchedulerFillFirst, candidates); second.ID != "a" {
		t.Fatalf("fill-first second=%q, want a", second.ID)
	}
	if first := pickSchedulerCandidateByStrategy("round", cpaSchedulerRoundRobin, candidates); first.ID != "a" {
		t.Fatalf("round-robin first=%q, want a", first.ID)
	}
	if second := pickSchedulerCandidateByStrategy("round", cpaSchedulerRoundRobin, candidates); second.ID != "z" {
		t.Fatalf("round-robin second=%q, want z", second.ID)
	}
}

func resetSchedulerSelectionState(t *testing.T) {
	t.Helper()
	globalSchedulerRotation.reset()
	t.Cleanup(globalSchedulerRotation.reset)
}

func TestLegacyCodexRestrictedSchedulerFollowsStrategyWithoutBinding(t *testing.T) {
	resetSchedulerSelectionState(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("routing:\n  strategy: fill-first\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CPA_TOKEN_USAGE_DIR", dir)
	t.Setenv("CPA_CONFIG_PATH", configPath)
	resetCPASchedulerStrategyCache()
	t.Cleanup(resetCPASchedulerStrategyCache)
	s := &store{}
	t.Cleanup(s.close)
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if _, err := db.Exec(`INSERT INTO invalid_auths
		(auth_id,auth_index,provider,reason,invalidated_at,active,last_status_code)
		VALUES ('blocked','blocked','codex','invalid',?,1,401)`, now); err != nil {
		t.Fatal(err)
	}
	request := schedulerPickRequest{
		Provider: "codex", Model: "gpt-test",
	}
	request.Candidates = []schedulerAuthCandidate{
		{ID: "blocked", Provider: "codex", Priority: 1, Attributes: map[string]string{"auth_index": "blocked"}},
		{ID: "b", Provider: "codex", Priority: 1, Attributes: map[string]string{"auth_index": "b"}},
		{ID: "a", Provider: "codex", Priority: 1, Attributes: map[string]string{"auth_index": "a"}},
	}
	for i := 0; i < 2; i++ {
		response, err := s.pickAuth(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		if !response.Handled || response.AuthID != "a" {
			t.Fatalf("fill-first response[%d]=%+v, want a", i, response)
		}
	}
	if err := os.WriteFile(configPath, []byte("routing: {strategy: round-robin}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"a", "b"} {
		response, err := s.pickAuth(context.Background(), request)
		if err != nil || !response.Handled || response.AuthID != want {
			t.Fatalf("round-robin got %+v, err=%v, want %s", response, err, want)
		}
	}
}

func TestSchedulerDelegatesFilteredPoolToCPA(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	db, _, err := s.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if _, err := db.Exec(`INSERT INTO invalid_auths
		(auth_id,auth_index,provider,reason,invalidated_at,active,last_status_code)
		VALUES ('blocked','blocked','codex','invalid',?,1,401)`, now); err != nil {
		t.Fatal(err)
	}
	blocked := schedulerAuthCandidate{ID: "blocked", Provider: "codex", Priority: 10}
	for _, other := range []schedulerAuthCandidate{
		{ID: "healthy", Provider: "codex"},
		{ID: "external", Provider: "codex", Attributes: map[string]string{"auth_type": "apikey"}},
		{ID: "another-provider", Provider: "other"},
	} {
		t.Run(other.ID, func(t *testing.T) {
			req := schedulerPickRequest{
				hostExclusions: true, Providers: []string{"codex"}, Model: "test",
				Candidates: []schedulerAuthCandidate{blocked, other},
			}
			if other.Provider != "codex" {
				req.Providers = append(req.Providers, other.Provider)
			}
			got, err := s.pickAuth(ctx, req)
			if err != nil || got.Handled || got.AuthID != "" || len(got.ExcludeCandidates) != 1 || got.ExcludeCandidates[0] != blocked.ID {
				t.Fatalf("expected CPA to choose after excluding blocked, got %+v, err=%v", got, err)
			}
		})
	}
}

func TestSchedulerRotationUsesHighestPriorityAndStableOrder(t *testing.T) {
	var rotation schedulerRotationManager
	candidates := []schedulerAuthCandidate{
		{ID: "z-high", Priority: 9},
		{ID: "low", Priority: 1},
		{ID: "a-high", Priority: 9},
	}
	if got := rotation.pick("codex\x00model", candidates); got.ID != "a-high" {
		t.Fatalf("first pick = %q, want a-high", got.ID)
	}
	reordered := []schedulerAuthCandidate{candidates[2], candidates[0], candidates[1]}
	if got := rotation.pick("codex\x00model", reordered); got.ID != "z-high" {
		t.Fatalf("second pick = %q, want z-high", got.ID)
	}
	if got := rotation.pick("codex\x00model", candidates); got.ID != "a-high" {
		t.Fatalf("third pick = %q, want a-high", got.ID)
	}
}
