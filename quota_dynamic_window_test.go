package main

import (
	"context"
	"testing"
	"time"
)

func TestQuotaWindowLabelUsesReportedDuration(t *testing.T) {
	tests := []struct {
		name string
		d    time.Duration
		want string
	}{
		{"five hour", 5 * time.Hour, "5h"},
		{"week", 7 * 24 * time.Hour, "7d"},
		{"month", 30 * 24 * time.Hour, "month"},
		{"fourteen days", 14 * 24 * time.Hour, "14d"},
		{"two hours", 2 * time.Hour, "2h"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := quotaWindowLabelForDuration(tt.d); got != tt.want {
				t.Fatalf("quotaWindowLabelForDuration(%s)=%q, want %q", tt.d, got, tt.want)
			}
		})
	}
}

func TestQuotaWindowLabelDoesNotInferMissingWindow(t *testing.T) {
	if got := quotaWindowLabel(quotaWindowSnapshot{Presence: quotaWindowAbsent}); got != "" {
		t.Fatalf("absent quota window label=%q, want empty", got)
	}
	if got := quotaWindowLabel(quotaWindowSnapshot{}); got != "window" {
		t.Fatalf("unknown quota window label=%q, want window", got)
	}
}

func TestQuotaProbePreservesAbsentAndDynamicWindows(t *testing.T) {
	s := newTestStore(t)
	db, _, err := s.open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if _, err := db.Exec(`
INSERT INTO quota_trigger_runs (
  auth_id, auth_index, source, provider, auth_file, auth_file_mtime, mode, status, http_status,
  started_at, finished_at, primary_used_percent, primary_reset_at, secondary_used_percent, secondary_reset_at,
  primary_window_presence, primary_limit_window_seconds, primary_reset_after_seconds,
  secondary_window_presence, secondary_limit_window_seconds, secondary_reset_after_seconds
) VALUES ('dynamic', 'dynamic.json', 'dynamic', 'codex', 'dynamic.json', 11, 'probe', 'success', 200,
  ?, ?, NULL, NULL, 21, ?, 'absent', NULL, NULL, 'present', ?, ?)`,
		now-2, now-1, now+14*24*60*60, 14*24*60*60, 14*24*60*60-1); err != nil {
		t.Fatal(err)
	}
	accounts := []accountRow{{AuthID: "dynamic", AuthIndex: "dynamic.json", Source: "dynamic", AuthFile: "dynamic.json", AuthFileMTime: 11}}
	applyLatestQuotaSnapshots(context.Background(), db, accounts, now-3600)
	if accounts[0].PrimaryQuotaWindowPresence != string(quotaWindowAbsent) || accounts[0].PrimaryUsedPercent != nil {
		t.Fatalf("primary absent snapshot=%+v", accounts[0])
	}
	if accounts[0].SecondaryQuotaWindowPresence != string(quotaWindowPresent) || accounts[0].SecondaryQuotaWindow != "14d" || accounts[0].SecondaryQuotaWindowSeconds != 14*24*60*60 {
		t.Fatalf("secondary dynamic snapshot=%+v", accounts[0])
	}
}
