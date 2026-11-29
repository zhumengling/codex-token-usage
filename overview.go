package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Only this projection of the credential inventory may reach the dashboard.
type poolFile struct {
	File     string `json:"file"`
	Label    string `json:"label"`
	State    string `json:"state"`
	Requests *int64 `json:"requests,omitempty"`
	index    string
	pool     string
}
type poolModule struct {
	Name   string         `json:"name"`
	Total  int            `json:"total"`
	States map[string]int `json:"states"`
}
type endpointModule struct {
	Family   string `json:"family"`
	Label    string `json:"label,omitempty"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled"`
	Requests int64  `json:"requests"`
	Failed   int64  `json:"failed"`
	Last     int64  `json:"last"`
}

func poolName(raw string) string {
	switch v := strings.ToLower(strings.TrimSpace(raw)); v {
	case "codex", "openai", "chatgpt":
		return "codex"
	case "grok", "xai":
		return "xai"
	case "google", "gemini":
		return "gemini"
	case "claude", "anthropic":
		return "anthropic"
	case "apikey", "api_key", "api-key", "key", "":
		return ""
	default:
		return v
	}
}
func isFileAPIKey(doc map[string]any) bool {
	for _, field := range []string{"type", "auth_type", "account_type"} {
		switch strings.ToLower(stringFromAny(doc[field])) {
		case "api_key", "apikey", "api-key":
			return true
		}
	}
	return stringFromAny(doc["api_key"]) != "" || stringFromAny(doc["api-key"]) != ""
}
func readPoolFiles() ([]poolFile, string, bool) {
	files, status := accountFileInventory()
	raw, err := hostAuthCaller("host.auth.list", map[string]any{})
	var list hostAuthListResponse
	hostOK := err == nil && json.Unmarshal(raw, &list) == nil && list.Files != nil
	byFile := make(map[string]poolFile)
	for _, f := range files {
		name := poolName(f.FileProvider)
		if name == "" || f.FileAPIKey {
			continue
		}
		state := "unknown"
		if f.Disabled {
			state = "disabled"
		} else if f.Expired {
			state = "expired"
		} else if hostOK {
			state = "waiting"
		}
		byFile[f.AuthFile] = poolFile{File: f.AuthFile, Label: firstNonEmptyString(f.Email, f.Name, f.AuthFile), State: state, pool: name}
	}
	for _, e := range list.Files {
		name := poolName(firstNonEmptyString(e.Provider, e.Type))
		file := firstNonEmptyString(fileNameIfJSON(e.Path), fileNameIfJSON(e.Name), fileNameIfJSON(e.ID))
		if name == "" || pluginOwnedHostAuthEntry(e) || codexHostAuthSourceKind(e, file) != authSourceKindFile || strings.EqualFold(e.AccountType, "api_key") {
			continue
		}
		f, exists := byFile[file]
		if !exists && status == "ok" {
			continue
		}
		if exists && f.pool != name {
			continue
		}
		state := "available"
		switch {
		case e.Disabled || e.Status == "disabled" || f.State == "disabled":
			state = "disabled"
		case e.Expired || e.Status == "expired" || f.State == "expired":
			state = "expired"
		case e.Unavailable || e.Status == "error" || e.Status == "unavailable":
			state = "unavailable"
		case !hostOK:
			state = "unknown"
		}
		byFile[file] = poolFile{File: file, Label: firstNonEmptyString(e.Email, e.Account, f.Label, file), State: state, index: e.AuthIndex, pool: name}
	}
	out := make([]poolFile, 0, len(byFile))
	for _, f := range byFile {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out, status, hostOK
}
func poolModules(files []poolFile) []poolModule {
	groups := map[string]*poolModule{}
	for _, f := range files {
		p := groups[f.pool]
		if p == nil {
			p = &poolModule{Name: f.pool, States: map[string]int{}}
			groups[f.pool] = p
		}
		p.Total++
		p.States[f.State]++
	}
	out := make([]poolModule, 0, len(groups))
	for _, p := range groups {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Reports for logical endpoints combine their credentials. Existing credential
// reports and exports retain their names and individual quota observations.
func (inv providerConfigInventory) moduleEntries() []providerConfigEntry {
	entries := make([]providerConfigEntry, 0, len(inv.modules))
	for _, m := range inv.modules {
		entries = append(entries, m.Credential)
	}
	return entries
}
func endpointModules(ctx context.Context, db *sql.DB, inv providerConfigInventory, since int64) ([]*endpointModule, error) {
	groups := map[string]*endpointModule{}
	for _, m := range inv.modules {
		p := groups[m.Name]
		if p == nil {
			p = &endpointModule{Name: m.Name, Family: m.Credential.Provider, Label: m.Label, Disabled: true}
			groups[m.Name] = p
		}
		p.Disabled = p.Disabled && m.Disabled

	}
	out := make([]*endpointModule, 0, len(groups))
	if len(groups) == 0 {
		return out, nil
	}
	entries := inv.moduleEntries()
	rows, err := db.QueryContext(ctx, "SELECT "+cpaProviderSQLWithEntries(entries)+" AS endpoint,SUM(CASE WHEN requested_at>=? THEN request_count ELSE 0 END),SUM(CASE WHEN requested_at>=? AND (failed=1 OR (status_code<>0 AND status_code NOT BETWEEN 200 AND 299)) THEN request_count ELSE 0 END),MAX(last_request_at) FROM usage_reporting WHERE "+moduleScopeSQL(entries)+" GROUP BY endpoint", since, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var req, failed, last int64
		if err := rows.Scan(&name, &req, &failed, &last); err != nil {
			return nil, err
		}
		if p := groups[name]; p != nil {
			p.Requests = req
			p.Failed = failed
			p.Last = last
		}
	}
	for _, p := range groups {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) || (strings.EqualFold(out[i].Name, out[j].Name) && out[i].Name < out[j].Name)
	})
	return out, rows.Err()
}
func moduleScopeSQL(entries []providerConfigEntry) string {
	return usageScopeSQLWithEntries("other", entries) + " AND ((" + apiKeyAuthTypeSQL + ") OR (lower(auth_type) <> 'oauth' AND lower(auth_id) NOT LIKE '%.json' AND lower(source) NOT LIKE '%.json'))"
}
func poolUsage(ctx context.Context, db *sql.DB, files []poolFile, name string, since int64) ([]poolFile, error) {
	out := []poolFile{}
	identity := map[string]int{}
	for _, f := range files {
		if f.pool != name {
			continue
		}
		i := len(out)
		out = append(out, f)
		for _, id := range []string{f.File, f.index} {
			if id == "" {
				continue
			}
			if prev, ok := identity[id]; ok && prev != i {
				identity[id] = -1
			} else {
				identity[id] = i
			}
		}
	}
	rows, err := db.QueryContext(ctx, "SELECT provider,auth_index,auth_id,SUM(request_count) FROM usage_reporting WHERE requested_at>=? AND NOT ("+apiKeyAuthTypeSQL+") GROUP BY provider,auth_index,auth_id", since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var provider, index, id string
		var count int64
		if err := rows.Scan(&provider, &index, &id, &count); err != nil {
			return nil, err
		}
		if poolName(provider) != name {
			continue
		}
		i, ok := identity[index]
		if !ok {
			i, ok = identity[id]
		}
		if !ok || i < 0 {
			continue
		}
		if out[i].Requests == nil {
			out[i].Requests = new(int64)
		}
		*out[i].Requests += count
	}
	return out, rows.Err()
}
func handleOverview(req managementRequest, window, view string) managementResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, path, err := globalStore.open(ctx)
	if err != nil {
		return jsonResponse(http.StatusServiceUnavailable, map[string]string{"error": "database_unavailable"})
	}
	since, label := windowStart(window)
	files, status, hostOK := readPoolFiles()
	data := map[string]any{"version": pluginVersion, "window": label, "generated_at": time.Now().UTC(), "file_status": status, "host_ok": hostOK}
	if view == "pool" {
		data["files"], err = poolUsage(ctx, db, files, firstQuery(req.Query, "pool", ""), since)
	} else {
		inv := readProviderInventory()
		data["pools"] = poolModules(files)
		data["endpoints"], err = endpointModules(ctx, db, inv, since)
		data["config_status"] = inv.status
		data["ingestion"] = globalStore.ingestion.status()
		data["recovery"] = latestRecoveryStatus(path)
	}
	if err != nil {
		return jsonResponse(http.StatusServiceUnavailable, map[string]string{"error": "overview_query_failed"})
	}
	response := jsonResponse(http.StatusOK, data)
	response.Headers["cache-control"] = []string{"no-store"}
	return response
}
