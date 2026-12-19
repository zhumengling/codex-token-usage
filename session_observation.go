package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// Persist only local pseudonyms and recognized error codes. The usage callback
// reports CPA's session identity, which may differ from the outbound header.
func attachCodexObservation(ctx context.Context, tx *sql.Tx, rec usageRecord, detail *executionDetail) error {
	if !strings.EqualFold(strings.TrimSpace(rec.Provider), "codex") || isCodexAPIKeyUsageRecord(rec) {
		return nil
	}
	if rec.Failed {
		detail.UpstreamCode = codexObservedCode(rec.Failure.Body)
	}
	session := strings.TrimSpace(rec.SessionID)
	if session == "" {
		return nil
	}
	var key []byte
	if err := tx.QueryRowContext(ctx, "SELECT secret FROM session_diagnostic_key WHERE id=1").Scan(&key); err != nil {
		return err
	}
	ref := func(kind, scope, value string) string {
		mac := hmac.New(sha256.New, key)
		// JSON string tuples give unambiguous field boundaries even for escaped input.
		encoded, _ := json.Marshal([3]string{kind, scope, value})
		mac.Write(encoded)
		return hex.EncodeToString(mac.Sum(nil)[:12])
	}
	detail.SessionRef = ref("session", rec.APIKey, session)
	if id := strings.TrimSpace(rec.AuthID); id != "" {
		detail.CredentialRef = ref("credential", "", id)
	}
	return nil
}

func codexObservedCode(body string) string {
	type signal struct{ Code string }
	var envelope struct {
		signal
		Error    signal
		Body     struct{ Error signal }
		Response struct{ Error signal }
	}
	if len(body) > 1<<20 || json.Unmarshal([]byte(body), &envelope) != nil {
		return ""
	}
	for _, item := range []signal{envelope.Error, envelope.Body.Error, envelope.Response.Error, envelope.signal} {
		switch item.Code {
		case "server_is_overloaded", "rate_limit_exceeded", "subscription_sharing_usage_limit_exceeded", "model_at_capacity", "turn_rate_limit_exceeded", "usage_limit_reached":
			return item.Code
		}
	}
	return ""
}
