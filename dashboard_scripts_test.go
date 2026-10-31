package main

import (
	"strings"
	"testing"
)

func TestDashboardCacheTokensDoesNotDoubleCountOverlappingFields(t *testing.T) {
	markers := []string{
		`const cached=Number(r.cached_tokens||0),read=Number(r.cache_read_tokens||0),creation=Number(r.cache_creation_tokens||0);`,
		`return Math.max(cached-read-creation,0)+read;`,
		`function cacheWriteTokens(r){return Math.max(0,Number(r.cache_creation_tokens||0))}`,
		`cacheInputIncludesDetails(r)?Math.max(input,cache):input+cache`,
		`function cacheRate(r){return ratio(cacheTokens(r),cacheInputTotal(r))}`,
		`provider.includes('claude')||provider.includes('anthropic')`,
	}
	for _, marker := range markers {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard cache normalization missing %q", marker)
		}
	}
	if strings.Contains(dashboardScripts, `(r.cached_tokens||0)+(r.cache_read_tokens||0)+(r.cache_creation_tokens||0)`) {
		t.Fatal("dashboard still double-counts overlapping cache fields")
	}
}

func TestPoolTabSwitchReappliesLocale(t *testing.T) {
	start := strings.Index(dashboardScripts, "function switchPage(page){")
	if start < 0 {
		t.Fatal("switchPage function not found")
	}
	end := strings.Index(dashboardScripts[start:], "\nfunction providerID(")
	if end < 0 {
		t.Fatal("switchPage function end not found")
	}
	switchPage := dashboardScripts[start : start+end]
	renderAt := strings.Index(switchPage, "renderPoolPage(lastData);")
	localeAt := strings.Index(switchPage, "applyLocale();")
	if renderAt < 0 || localeAt < 0 || localeAt < renderAt {
		t.Fatalf("pool tab switch must reapply locale after rendering: %q", switchPage)
	}
}

func TestDashboardStartsOnInventoryOverview(t *testing.T) {
	if !strings.Contains(dashboardBody, `data-page="overview" class="page-on"`) || strings.Contains(dashboardBody, `data-target="codex"`) {
		t.Fatal("home must be the only initial workspace")
	}
}

func TestPoolColumnToggleLabelSurvivesLocaleRefresh(t *testing.T) {
	// applyLocale restores each text node from its cached source, so the pool
	// label must be a new node rather than an in-place edit of the old one.
	if !strings.Contains(dashboardScripts, `quotaToggle.parentElement.lastChild.replaceWith(document.createTextNode(`) {
		t.Fatal("pool column toggle label must be replaced with a new text node")
	}
}

func TestClaudePoolOpensTheAccountPoolPage(t *testing.T) {
	for _, marker := range []struct{ code, why string }{
		{`name==='anthropic'?'claude'`, "the Claude card and nav entry must open the Claude pool, not the file list"},
		{`const content=page==='xai'||page==='claude'?'codex'`, "the Claude pool must reuse the account-pool page"},
		{`['codex','xai','claude'].filter(k=>poolAccounts(lastData,k).length)`, "history must link to the Claude pool, since its usage leaves the provider totals"},
		{`find(p=>poolTarget(p.name)===data.provider)`, "the Claude pool must show the anthropic inventory"},
		{`trend_coverage?.[data.provider]`, "the Claude trend must use its own coverage"},
		{`if(isClaudePool())loadClaudeQuota(key,forceRefresh);`, "only the Claude pool may fetch the quota estimate"},
	} {
		if !strings.Contains(dashboardScripts, marker.code) {
			t.Fatalf("%s: missing %q", marker.why, marker.code)
		}
	}
}

func TestClaudeWindowShowsAPlanChange(t *testing.T) {
	for _, marker := range []string{
		"claudeCacheLine(w)+claudeChangeLine(w)",
		"c.previous_cache_price_ratio!=null",
		"'额度消耗速度变为此前的 ':'Quota now burns at '",
		"'回归已去掉变化前的 ':'The fit leaves out the earlier '",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard script missing Claude plan change marker %q", marker)
		}
	}
}

func TestClaudeWindowShowsUsageOutsideCPA(t *testing.T) {
	for _, marker := range []string{
		"claudeOtherLine(w)+claudeCacheLine(w)",
		"api.other_usd>=api.limit_usd/100",
		"w.screened_steps>0",
		"'其他来源 约 ':'Outside CPA ~'",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard script missing Claude outside-usage marker %q", marker)
		}
	}
}

func TestClaudeWindowShowsWhereTheCachePriceComesFrom(t *testing.T) {
	for _, marker := range []string{
		"f.cache_price_from?' · 取自 '+f.cache_price_from+' 窗口'",
		"f&&f.available&&!f.cache_price_from",
		"' · 取自 ':' · from the '",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard script missing Claude cache price source marker %q", marker)
		}
	}
}

func TestXAITierDisplayUsesMetadataFields(t *testing.T) {
	for _, marker := range []string{"r.xai_tier", "tier-free", "tier-super", "tier-heavy", "套餐分布"} {
		if !strings.Contains(dashboardScripts+dashboardStyles, marker) {
			t.Fatalf("xAI tier display marker %q not found", marker)
		}
	}
}

func TestXAIStateCardsOpenManagementViews(t *testing.T) {
	for _, marker := range []string{
		"function xaiManagementRows(states)",
		"xai?'xAI 401 失效账号':'管理 401 失效账号'",
		"xai?'xAI 权限拒绝账号':'管理 402 工作区失效账号'",
		"xai?'xAI 429 状态':'管理 429 禁用账号'",
		"function manageXAIStateRows(rows,prefix,confirmText,runningText)",
		"function releaseXAIStateRows(rows,confirmText,runningText)",
		"managementXAIStateResolveApi",
		"processInvalidAuthFileRows(fileRows,key,'xai')",
		"function xaiAuthFiles(files)",
		"data-workspace-delete=",
		"data-autoban-release-one=",
		"document.getElementById('invalid-auth-card').disabled=false",
		"document.getElementById('workspace-deactivated-card').disabled=false",
		"document.getElementById('autoban-release-card').disabled=false",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("xAI state management marker %q not found", marker)
		}
	}
	for _, forbidden := range []string{"这里只读显示", "if(xai)invalidAuthSelected=new Set()", "if(xai)workspaceDeactivatedSelected=new Set()", "if(xai)autobanReleaseSelected=new Set()"} {
		if strings.Contains(dashboardScripts, forbidden) {
			t.Fatalf("xAI state management is still read-only via %q", forbidden)
		}
	}
	for _, forbidden := range []string{
		"function openInvalidAuthModal(){\n  if(isXAIPool())return;",
		"function openWorkspaceDeactivatedModal(){\n  if(isXAIPool())return;",
		"function openAutobanReleaseModal(){\n  if(isXAIPool())return;",
	} {
		if strings.Contains(dashboardScripts, forbidden) {
			t.Fatalf("xAI state card is still blocked by %q", forbidden)
		}
	}
}

func TestCodexPoolDataCarriesForbiddenAuths(t *testing.T) {
	if !strings.Contains(dashboardScripts, "forbidden_auths:data.forbidden_auths||[]") {
		t.Fatal("Codex pool data must carry standalone 403 auth records into insights")
	}
}

func TestDashboardExplainsWaitingRuntimeAccountsAndStaleCandidates(t *testing.T) {
	for _, marker := range []string{"waiting_runtime_load", "等待 CPA 加载", "candidate_pool_stale", "CPA 候选缺少"} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard missing Issue #12 diagnostic marker %q", marker)
		}
	}
}

func TestInvalidAuthManagementUsesUnfilteredCountsAndPartialDeleteResults(t *testing.T) {
	for _, marker := range []string{
		"const allInvalidRows=",
		"const allWorkspaceRows=",
		"deleteAuthFilesInBatches(names,key)",
		"parseInvalidAuthFileDeleteOutcomes(res,body,batch)",
		"/\\.json$/i.test(name)?name:''",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("401 management marker %q not found", marker)
		}
	}
}

func TestAuthFileDeleteUsesBoundedQueryBatches(t *testing.T) {
	for _, marker := range []string{
		"const authFileDeleteBatchSize=25",
		"name='+encodeURIComponent(name)",
		"fetch(authFileDeleteURL(batch),{method:'DELETE'",
		"offset+=authFileDeleteBatchSize",
		"res.status===207",
		"res.status===404",
		"失败原因：",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("auth file query delete marker %q not found", marker)
		}
	}
	if strings.Contains(dashboardScripts, "body:JSON.stringify({names:names})") {
		t.Fatal("auth-file DELETE must not send the legacy JSON names body")
	}
	parseStart := strings.Index(dashboardScripts, "function parseInvalidAuthFileDeleteOutcomes")
	parseEnd := strings.Index(dashboardScripts[parseStart:], "\nconst authFileDeleteBatchSize")
	if parseStart < 0 || parseEnd < 0 {
		t.Fatal("auth-file delete outcome parser not found")
	}
	parser := dashboardScripts[parseStart : parseStart+parseEnd]
	partialAt := strings.Index(parser, "res&&res.status===207")
	okAt := strings.Index(parser, "res&&res.ok")
	if partialAt < 0 || okAt < 0 || partialAt > okAt {
		t.Fatal("HTTP 207 must be parsed before the generic 2xx success branch")
	}
}

func TestInvalidAuthReplacementCheckUsesSecondPrecision(t *testing.T) {
	for _, marker := range []string{
		"const recordedSeconds=Math.floor(recorded>1e12?recorded/1000:recorded)",
		"Math.floor(liveMs/1000)>recordedSeconds",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("replacement timestamp precision marker %q not found", marker)
		}
	}
	if strings.Contains(dashboardScripts, "liveMs>0&&liveMs>recordedMs") {
		t.Fatal("sub-second host timestamps must not mark an unchanged auth file as replaced")
	}
}

func TestNonStandardAuthImportUIUsesPluginHostSaveFlow(t *testing.T) {
	for _, marker := range []string{
		"账号 JSON 导入",
		"auth-import/preview",
		"auth-import/commit",
		"host.auth.save",
		"无 RT",
	} {
		if !strings.Contains(dashboardBody+dashboardScripts, marker) && !strings.Contains(dashboardBody+dashboardScripts+dashboardStyles, marker) {
			t.Fatalf("auth import UI marker %q not found", marker)
		}
	}
}

func TestInvalidAuthManagementSeparatesSourcesAndResolvesStableIDs(t *testing.T) {
	for _, marker := range []string{
		"invalid-auths/resolve",
		"/v0/management/auth-files/status",
		"auth_source_kind",
		"runtime_only",
		"sameStableAuthIdentity",
		"Object.freeze(selected.map",
		"data-invalid-runtime-disable",
		"file_deleted",
		"file_absent",
		"runtime_disabled",
		"replacement_kept",
		"invalidAuthFileIdentityChanged",
		"invalid_auth_status_code",
		"forbidden_auths",
		"isCredentialStateBan",
		"403 拒绝",
		"renderOpenManagementModals",
		"原本不存在",
		"替换文件已保留",
		"临时禁用",
		"已经解除",
		"不可处理",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("401 stable cleanup marker %q not found", marker)
		}
	}
	for _, marker := range []string{"处理所有 401 账号", "处理选中"} {
		if !strings.Contains(dashboardBody, marker) {
			t.Fatalf("401 management UI marker %q not found", marker)
		}
	}
}

func TestQuotaActivationDashboardRequiresPreviewConfirmationAndBilingualCopy(t *testing.T) {
	for _, marker := range []string{
		"一次性启动额度窗口",
		"managementQuotaActivationPreviewApi",
		"managementQuotaActivationRunApi",
		"quotaActivationPreview.confirmation_token",
		"!!preview.force===document.getElementById('quota-activation-force').checked",
		"quota-activation-ack",
		"quotaActivationWindowTransitionHTML(row.before&&row.before.primary,row.after&&row.after.primary)",
		"quota-activation-pagination",
		"quotaActivationPageSize=50",
		"强制恢复模式必须先明确勾选账号。",
		"不保证恰好消耗一个 Token",
		"Primary 上报窗口（前 → 后）",
		"window.limit_window_seconds",
		"window.reset_after_seconds",
		"window.presence==='absent'",
		"'所有上报窗口均已验证':'All reported windows verified'",
		"'已发送但验证未知':'Sent; verification unknown'",
		"'尚未确认活跃窗口已刷新，且安全边界尚未到达':'No active-to-fresh reset or elapsed safe boundary has been established'",
		"'duplicate_cycle':'No active-to-fresh reset or elapsed safe boundary has been established'",
	} {
		if !strings.Contains(dashboardBody+dashboardScripts+dashboardStyles, marker) {
			t.Fatalf("quota activation UI marker %q not found", marker)
		}
	}
	for _, forbidden := range []string{"access_token", "refresh_token", "Authorization: Bearer"} {
		if strings.Contains(dashboardBody, forbidden) {
			t.Fatalf("quota activation HTML contains credential marker %q", forbidden)
		}
	}
}

func TestEnglishLocaleTranslatesDynamicPhrasesBeforeUnits(t *testing.T) {
	for _, marker := range []string{
		"'账号 JSON 导入':'Import account JSON'",
		"'窗口：':'Window: '",
		"Object.entries(i18nEn).sort((left,right)=>right[0].length-left[0].length)",
		"translatedPhrases.forEach(pair=>exact(pair[0],pair[1]))",
		"'部分模型缺价格':'Some model prices missing'",
		"'管理接口':'Management API'",
		"'显示接入点':'Show endpoints'",
	} {
		if !strings.Contains(dashboardScripts, marker) {
			t.Fatalf("dashboard script missing English dynamic-phrase translation marker %q", marker)
		}
	}
}
