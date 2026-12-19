package main

import (
	"testing"
)

func TestOAuthUsageWithCPAAccessKeyIsNotExternalAPIKey(t *testing.T) {
	rec := usageRecord{
		Provider:  "codex",
		APIKey:    "sk-cpa-access-key",
		AuthID:    "codex-user@example.com-plus.json",
		AuthIndex: "stable-oauth-index",
		AuthType:  "oauth",
		Source:    "user@example.com",
	}
	if isCodexAPIKeyUsageRecord(rec) {
		t.Fatal("OAuth usage was misclassified as an external Codex API-key request")
	}
	rec.AuthType = "apikey"
	if !isCodexAPIKeyUsageRecord(rec) {
		t.Fatal("explicit API-key usage was not classified as an external Codex API-key request")
	}
}
