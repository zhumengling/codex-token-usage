package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestSchedulerStateFastPathAvoidsOpeningDatabase(t *testing.T) {
	resetSchedulerStateForTest()
	t.Cleanup(resetSchedulerStateForTest)
	globalSchedulerState.setRestricted("codex", false)

	s := &store{}
	globalStore = s
	t.Cleanup(func() {
		s.close()
		globalStore = &store{}
	})
	resp, err := s.pickAuthOnce(context.Background(), schedulerPickRequest{
		Provider: "codex",
		Model:    "gpt-5.5",
		Candidates: []schedulerAuthCandidate{
			{ID: "alice", Provider: "codex", Priority: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Handled {
		t.Fatalf("response=%+v, want native scheduler delegation", resp)
	}
	if s.db != nil {
		t.Fatal("healthy fast path opened SQLite")
	}
}

func TestSchedulerStateRefreshTracksActiveRestrictions(t *testing.T) {
	resetSchedulerStateForTest()
	t.Cleanup(resetSchedulerStateForTest)
	s := newTestStore(t)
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
	if _, err := db.Exec(`INSERT INTO xai_account_states
		(state_key, provider, state, reason, observed_at, reset_at, active)
		VALUES ('grok', 'xai', 'rate_limited', 'test', ?, ?, 1)`, now, now+60); err != nil {
		t.Fatal(err)
	}
	if err := globalSchedulerState.refresh(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if !globalSchedulerState.needsDatabase("codex") {
		t.Fatal("active Codex ban was not cached")
	}
	if !globalSchedulerState.needsDatabase("xai") {
		t.Fatal("active xAI state was not cached")
	}
}

func TestSchedulerStateRefreshDoesNotOverwriteConcurrentRestriction(t *testing.T) {
	var cache schedulerStateCache
	cache.setRestricted("codex", false)

	loaderStarted := make(chan struct{})
	allowLoaderReturn := make(chan struct{})
	refreshDone := make(chan error, 1)
	go func() {
		refreshDone <- cache.refreshWithLoader(func() (schedulerRestrictionState, error) {
			close(loaderStarted)
			<-allowLoaderReturn
			return schedulerRestrictionState{}, nil
		})
	}()

	<-loaderStarted
	cache.setRestricted("codex", true)
	close(allowLoaderReturn)
	if err := <-refreshDone; err != nil {
		t.Fatal(err)
	}
	if !cache.needsDatabase("codex") {
		t.Fatal("stale refresh result overwrote a concurrent Codex restriction")
	}
	if cache.needsDatabase("xai") {
		t.Fatal("unchanged xAI generation did not accept the refresh result")
	}
}

func TestCodexRestrictionWritesMarkSchedulerState(t *testing.T) {
	withCodexHostAuthSource(t, func(method string, payload any) (json.RawMessage, error) {
		if method != "host.auth.list" {
			return nil, os.ErrNotExist
		}
		return json.Marshal(hostAuthListResponse{Files: []hostAuthFileEntry{{
			ID: "invalid-account", AuthIndex: "invalid-index", Name: "invalid-account.json", Provider: "codex",
		}}})
	})
	resetSchedulerStateForTest()
	t.Cleanup(resetSchedulerStateForTest)
	s := newTestStore(t)
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	globalSchedulerState.setRestricted("codex", false)
	if err := recordInvalidAuthIfNeeded(context.Background(), db, usageRecord{
		Provider:    "codex",
		AuthID:      "invalid-account",
		AuthIndex:   "invalid-index",
		RequestedAt: time.Now(),
	}, http.StatusUnauthorized); err != nil {
		t.Fatal(err)
	}
	if !globalSchedulerState.needsDatabase("codex") {
		t.Fatal("successful invalid-auth write did not restrict the scheduler cache")
	}
}

func TestQuotaProbeRestrictionWritesMarkSchedulerState(t *testing.T) {
	tests := []struct {
		status int
		runs   int
	}{
		{status: http.StatusUnauthorized, runs: 1},
		{status: http.StatusPaymentRequired, runs: 1},
		{status: http.StatusForbidden, runs: forbiddenInvalidAuthThreshold},
		{status: http.StatusTooManyRequests, runs: 1},
	}
	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			withCodexHostAuthSource(t, func(method string, payload any) (json.RawMessage, error) {
				if method != "host.auth.list" {
					return nil, os.ErrNotExist
				}
				return json.Marshal(hostAuthListResponse{Files: []hostAuthFileEntry{{
					ID: "probe-account", AuthIndex: "stable-probe-index", Name: "probe-account.json", Provider: "codex", Source: "file",
				}}})
			})
			resetSchedulerStateForTest()
			t.Cleanup(resetSchedulerStateForTest)
			s := newTestStore(t)
			db, _, err := s.open(context.Background())
			if err != nil {
				t.Fatal(err)
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if test.status == http.StatusTooManyRequests {
					w.Header().Set("x-codex-primary-reset-at", "4102444800")
					w.Header().Set("x-codex-primary-window-minutes", "300")
				}
				w.WriteHeader(test.status)
				if test.status == http.StatusPaymentRequired {
					_, _ = w.Write([]byte(`{"error":{"code":"payment_required"}}`))
				}
			}))
			t.Cleanup(server.Close)
			codexResponsesURLOverrideForTest = server.URL
			t.Cleanup(func() { codexResponsesURLOverrideForTest = "" })

			globalSchedulerState.setRestricted("codex", false)
			cfg := defaultPluginConfig()
			for i := 0; i < test.runs; i++ {
				run := executeQuotaProbeRequest(context.Background(), db, triggerAuthAccount{
					configuredAccount: configuredAccount{
						AuthID:    "probe-account",
						AuthIndex: "probe-account.json",
						Provider:  "codex",
						Source:    "probe@example.com",
					},
					AccessToken: "test-token",
				}, cfg)
				if run.HTTPStatus != test.status {
					t.Fatalf("HTTP status=%d, want %d", run.HTTPStatus, test.status)
				}
				if err := recordQuotaTriggerRun(context.Background(), db, run); err != nil {
					t.Fatal(err)
				}
				if err := applyQuotaTriggerAccountState(context.Background(), db, run); err != nil {
					t.Fatal(err)
				}
				if test.status == http.StatusForbidden && i+1 < forbiddenInvalidAuthThreshold && globalSchedulerState.needsDatabase("codex") {
					t.Fatalf("403 probe restricted scheduler after only %d failures", i+1)
				}
			}
			if test.status == http.StatusTooManyRequests {
				if globalSchedulerState.needsDatabase("codex") {
					t.Fatal("manual 429 must not change routing")
				}
				return
			}
			if !globalSchedulerState.needsDatabase("codex") {
				t.Fatalf("quota probe %d write did not restrict the scheduler cache", test.status)
			}
			var storedStatus int
			query := `SELECT last_status_code FROM invalid_auths WHERE active=1 AND auth_id='probe-account'`
			if err := db.QueryRow(query).Scan(&storedStatus); err != nil {
				t.Fatal(err)
			}
			if storedStatus != test.status {
				t.Fatalf("stored status=%d, want %d", storedStatus, test.status)
			}
			invalids, err := queryActiveInvalidAuths(context.Background(), db)
			if err != nil {
				t.Fatal(err)
			}
			available, filtered, _, _ := filterCodexSchedulerCandidates([]schedulerAuthCandidate{
				{ID: "probe-account", Provider: "codex", Priority: 1, Attributes: map[string]string{
					"auth_index": "probe-account.json",
					"auth_file":  "probe-account.json",
				}},
				{ID: "healthy-account", Provider: "codex", Priority: 1},
			}, invalids)
			if !filtered || len(available) != 1 || available[0].ID != "healthy-account" {
				t.Fatalf("filtered=%v available=%+v, want only healthy-account", filtered, available)
			}
		})
	}
}

func TestSuccessfulQuotaProbeClearsRecoveredRestriction(t *testing.T) {
	withCodexHostAuthSource(t, func(method string, payload any) (json.RawMessage, error) {
		if method != "host.auth.list" {
			return nil, os.ErrNotExist
		}
		return json.Marshal(hostAuthListResponse{Files: []hostAuthFileEntry{{
			ID: "probe-account", AuthIndex: "stable-probe-index", Name: "probe-account.json", Provider: "codex", Source: "file",
		}}})
	})
	resetSchedulerStateForTest()
	t.Cleanup(resetSchedulerStateForTest)
	s := newTestStore(t)
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := recordInvalidAuthIfNeeded(context.Background(), db, usageRecord{
		Provider: "codex", AuthID: "probe-account", AuthIndex: "probe-account.json", RequestedAt: time.Now(),
	}, http.StatusUnauthorized); err != nil {
		t.Fatal(err)
	}
	run := quotaTriggerRun{
		AuthID: "probe-account", AuthIndex: "probe-account.json", AuthFile: "probe-account.json", Provider: "codex", Status: "success", HTTPStatus: http.StatusOK,
		StartedAt: time.Now().Unix(), FinishedAt: time.Now().Unix(),
	}
	if err := recordQuotaTriggerRun(context.Background(), db, run); err != nil {
		t.Fatal(err)
	}
	if err := applyQuotaTriggerAccountState(context.Background(), db, run); err != nil {
		t.Fatal(err)
	}
	var active int
	if err := db.QueryRow(`SELECT active FROM invalid_auths WHERE auth_id='probe-account'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatalf("successful quota probe left invalid auth active=%d", active)
	}
}

func TestEmptySchedulerSnapshotClearsMatchingRestrictionGeneration(t *testing.T) {
	for _, provider := range []string{"codex", "xai"} {
		t.Run(provider, func(t *testing.T) {
			resetSchedulerStateForTest()
			t.Cleanup(resetSchedulerStateForTest)
			s := newTestStore(t)
			previousStore := globalStore
			globalStore = s
			t.Cleanup(func() {
				globalStore = previousStore
			})

			globalSchedulerState.setRestricted(provider, true)
			resp, err := s.pickAuthOnce(context.Background(), schedulerPickRequest{
				Provider: provider,
				Candidates: []schedulerAuthCandidate{
					{ID: "account", Provider: provider, Priority: 1},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if resp.Handled {
				t.Fatalf("response=%+v, want native scheduler delegation", resp)
			}
			if globalSchedulerState.needsDatabase(provider) {
				t.Fatal("empty database snapshot did not clear its matching restriction generation")
			}
		})
	}
}

func TestSchedulerStateGenerationClearRejectsNewRestriction(t *testing.T) {
	for _, provider := range []string{"codex", "xai"} {
		t.Run(provider, func(t *testing.T) {
			var cache schedulerStateCache
			cache.setRestricted(provider, true)
			staleGeneration := cache.generation(provider)
			cache.setRestricted(provider, true)
			if cache.clearRestrictedIfGeneration(provider, staleGeneration) {
				t.Fatal("stale generation cleared a newer restriction")
			}
			if !cache.needsDatabase(provider) {
				t.Fatal("newer restriction was lost after stale clear attempt")
			}
			if !cache.clearRestrictedIfGeneration(provider, cache.generation(provider)) {
				t.Fatal("matching generation did not clear restriction")
			}
			if cache.needsDatabase(provider) {
				t.Fatal("matching generation clear left restriction active")
			}
		})
	}
}

func TestSchedulerStatePendingWriteBlocksRefreshAndGenerationClear(t *testing.T) {
	for _, provider := range []string{"codex", "xai"} {
		t.Run(provider, func(t *testing.T) {
			var cache schedulerStateCache
			cache.setRestricted(provider, false)
			cache.beginRestrictionWrite(provider)
			pendingGeneration := cache.generation(provider)
			if cache.clearRestrictedIfGeneration(provider, pendingGeneration) {
				t.Fatal("pending restriction write was cleared")
			}
			if err := cache.refreshWithLoader(func() (schedulerRestrictionState, error) {
				return schedulerRestrictionState{}, nil
			}); err != nil {
				t.Fatal(err)
			}
			if !cache.needsDatabase(provider) {
				t.Fatal("empty refresh cleared a pending restriction write")
			}
			cache.finishRestrictionWrite(provider)
			if cache.clearRestrictedIfGeneration(provider, pendingGeneration) {
				t.Fatal("generation captured during pending write cleared committed restriction")
			}
			if !cache.needsDatabase(provider) {
				t.Fatal("finished restriction write was not retained")
			}
		})
	}
}
