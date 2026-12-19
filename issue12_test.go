package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func issue12HostAuthCaller(authFile, authIndex, email string, modTime int64) hostCallFunc {
	return func(method string, payload any) (json.RawMessage, error) {
		if method != "host.auth.list" {
			return nil, errors.New("unsupported host callback")
		}
		return json.Marshal(hostAuthListResponse{Files: []hostAuthFileEntry{{
			ID:        authFile,
			AuthIndex: authIndex,
			Name:      authFile,
			Path:      "/auth/" + authFile,
			Provider:  "codex",
			Email:     email,
			ModTime:   time.Unix(modTime, 0).UTC().Format(time.RFC3339),
		}}})
	}
}

func issue12SchedulerRequest(authFile string) schedulerPickRequest {
	return schedulerPickRequest{
		Provider: "codex",
		Model:    "gpt-test",
		Candidates: []schedulerAuthCandidate{{
			ID:       authFile,
			Provider: "codex",
			Priority: 1,
			Attributes: map[string]string{
				"path": "/auth/" + authFile,
			},
		}},
	}
}

func TestDeleteThenReaddSameJSONDoesNotRestoreOldRestriction(t *testing.T) {
	resetSchedulerStateForTest()
	t.Cleanup(resetSchedulerStateForTest)
	s := newTestStore(t)
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if _, err := db.Exec(`
INSERT INTO invalid_auths (
  auth_id, auth_index, source, provider, reason, invalidated_at, active,
  last_status_code, auth_file, auth_source_kind
) VALUES ('foo.json', 'foo.json', 'same@example.com', 'codex', '401 unauthorized', ?, 1, 401, 'foo.json', 'file')`, now-100); err != nil {
		t.Fatal(err)
	}
	generation := globalSchedulerState.generation("codex")
	if err := clearMissingConfiguredAuthState(context.Background(), db, nil, true); err != nil {
		t.Fatal(err)
	}
	if globalSchedulerState.generation("codex") <= generation {
		t.Fatal("deleting the old JSON did not invalidate scheduler state")
	}
	// Re-adding the same filename must not reactivate historical database rows.
	if err := clearMissingConfiguredAuthState(context.Background(), db, []configuredAccount{{
		AuthID: "new-stable-id", AuthIndex: "foo.json", AuthFile: "foo.json", Source: "same@example.com", Provider: "codex", AuthSourceKind: authSourceKindFile,
	}}, true); err != nil {
		t.Fatal(err)
	}
	var invalidActive int
	if err := db.QueryRow(`SELECT active FROM invalid_auths WHERE auth_id='foo.json'`).Scan(&invalidActive); err != nil {
		t.Fatal(err)
	}
	if invalidActive != 0 {
		t.Fatalf("re-added JSON restored old state: invalid=%d", invalidActive)
	}
}

func TestAllFilteredSchedulingForcesFreshHostAuthList(t *testing.T) {
	now := time.Now().Unix()
	email := "old@example.com"
	modTime := now - 200
	withCodexHostAuthSource(t, func(method string, payload any) (json.RawMessage, error) {
		return issue12HostAuthCaller("foo.json", "index-stable", email, modTime)(method, payload)
	})
	s := newTestStore(t)
	if accounts := readConfiguredAuthAccounts(); len(accounts) != 1 || accounts[0].Email != "old@example.com" {
		t.Fatalf("primed accounts = %+v", accounts)
	}
	email = "new@example.com"
	modTime = now - 10
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
INSERT INTO invalid_auths (auth_id,auth_index,source,provider,reason,invalidated_at,active,last_status_code,auth_file,auth_file_mtime,auth_source_kind)
VALUES ('foo.json','index-stable','old@example.com','codex','invalid',?,1,401,'foo.json',?,'file')`, now-100, now-200); err != nil {
		t.Fatal(err)
	}
	response, err := s.pickAuth(context.Background(), issue12SchedulerRequest("foo.json"))
	if err != nil || response.Handled {
		t.Fatalf("response=%+v err=%v, want forced refresh to release stale ban and delegate", response, err)
	}
}
