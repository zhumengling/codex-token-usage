# CPA Token Usage

CPA Token Usage is a CLIProxyAPI plugin for Codex account operation dashboards and AI provider usage analytics.

Current version: `0.1.58`

The dashboard remembers a verified management key in this browser by default. Uncheck the option on shared devices or use “忘记此设备” to clear it. Same-origin scripts can read browser storage.

Model rankings show the base input and output rates in USD per million tokens alongside estimated spend. The upstream model ID takes precedence over its client alias. A missing or non-token tariff is shown explicitly. Legacy DeepSeek V4.1 Flash estimates use the peak reference rate. New direct DeepSeek Flash requests use the documented UTC peak and off-peak schedule when the published tariff and holiday calendar cover the request. Historical Space Bunny Alpha usage uses its free preview rate.

The home page lists account pools discovered from authentication files and AI endpoints from the current CPA configuration. Its time selector controls request statistics. Open a card for details, or use 历史用量 to inspect past traffic.

## 模型计价与历史费率

首页按账号厂家和接入类型分组。从模型排行点击单价可查看报价来源、计价单位、生效日期和费率历史。接入点可设置带 UTC 生效日期的合同价或等价模型。相同生效日期的重复保存必须与原规则一致。

升级前的用量使用升级时保存的目录估算。升级后的请求按实际模型、接入来源、服务档位及请求发生时间记录费用。目录默认每六小时更新，缺价可触发一次后台提前查询，两次下载至少间隔十五分钟。目录条目可使用 ISO 日期或 RFC 3339 时间字段 `effective_from` 指定回填起点。缺少该字段的新增报价从目录观测时间生效。显式零价、缺少报价和缺少计量数据分别展示。每张图像单价需要宿主提供张数。2026 年 DeepSeek 官方直连的 Flash 费率已覆盖中国节假日。其他年份若缺少节假日日历，工作日峰时请求会等待费率确认。


### 用量诊断与回填

供应商详情按模型列出未计价请求、Token 和原因。合同可选 Token 单价，或对一个指定的上游指标按原单位定价（例如 `plugin:credits`）。计量合同以该指标作为整笔费用依据。保存前的预览按 UTC 生效日期、现有费率版本及保留的计量计算可恢复笔数。CPA 渠道目录可辅助选择等价模型。计价需要价格目录或接入点合同。

明细和日志导出保留宿主提供的模型、档位和原生计量。失败无状态码、客户端取消、旧版来源不明的 599 可分别筛选。流式请求在首 Token 后失败时保留已上报的用量。执行 ID 在用量保留期内去重；旧宿主无执行 ID 时继续逐条记录。

## Features

- Codex account pool dashboard with pagination, saved sorting, quota bars, 7d/month quota estimates, cost estimates, and light/dark compatible UI.
- AI provider pages grouped by CPA endpoint name, separated from Codex OAuth account-pool pricing and quota calculations.
- CPA v8 grouped `api-keys.codex` and legacy `codex-api-key` support. Codex API-key traffic is attributed per configured credential; unattributed traffic remains in provider totals, not the OAuth pool.
- Codex provider pages and exports show the last explicitly reported primary and secondary quota percentages, observation times and reset times. The summary API also returns `expires_at` (Unix seconds): the upstream reset time when available, otherwise observation time plus 24 hours. An expired observation remains visible as historical data. Missing quota is not zero; this feature sends no quota probes.
- Codex recent requests show a local pseudonym for the host-reported session and flag sessions observed on multiple credentials among the displayed rows. These observations do not identify upstream wire headers or the cause of a restriction. The plugin picker uses host canonical session identity and caller scope when supplied.
- Per-provider operations pages show status counts (including 401, 402, 403, 429 and 5xx), usage and estimated cost trends, paginated models and requests, and a shared monthly USD budget.
- Codex 429 auto-ban support with `reset_at` based recovery.
- 401 invalid-auth protection until the auth JSON file is replaced or removed.
- Suspicious external quota consumption detection for shared or resold accounts.
- Optional periodic Codex quota trigger that sends a tiny real Codex request to refresh/start server-reported quota windows.
- Authenticated Management UI/API workflow for previewing and activating fresh Codex quota windows exactly once per observed account cycle.
- Runtime diagnostics and local alerts are exposed in summary JSON for troubleshooting and plugin-store validation.
- CSV / JSON export support; the dashboard exposes account export buttons and the backend can export accounts, providers, models, and recent requests.
- Built-in price fallbacks plus automatic LiteLLM model price updates.
- Manual Chinese / English language switch saved in the browser.
- xAI account-pool dashboard for xAI OAuth JSON credentials, with xAI-specific 401/403/429 and free-usage-exhausted states.
- Claude subscription pool: the Claude card on the home page opens an account-pool page like Codex and xAI, with the 5h / 7d utilization from Claude response headers converted into a USD limit at API prices and at a fitted cache-hit price. Like Codex and xAI accounts, the logins leave the provider totals in 历史用量; Claude API keys stay there.
- xAI accounts are read through CPA `host.auth.list/get/get_runtime` when available, with filesystem fallback for older CPA versions; account rows classify Free, Super, and Heavy tiers from auth metadata.
- Non-standard Codex credential import converts ChatGPT Session, sub2api/account-product, 9router, Codex auth.json, AxonHub, Codex-Manager, and generic nested token JSON through CPA `host.auth.save`, with preview, conflict detection, and no-refresh-token warnings.
- Optional Codex/xAI Session affinity for scheduler requests: the same Session can stay on the same account; without a usable binding, filtered candidates follow CPA `routing.strategy` (`fill-first` or `round-robin`).
- Optional account-protection scheduling for Codex OAuth accounts: per-plan concurrency hard limits and rolling-window Token soft demotion.
- Account-protection and error filtering preserve CPA `fill-first` or `round-robin` selection within the highest-priority candidate tier.
- Configured accounts with no real requests display zero quota even when background health probes have captured quota headers.
- Provider-aware cache read/write normalization keeps OpenAI-compatible and Anthropic-style usage, cache hit rates, and cost estimates consistent.
- Summary cache keys are canonicalized and bounded in memory and SQLite for long-running installations.

## Install Manually

Download the matching release zip, then place the dynamic library under the CLIProxyAPI plugin directory:

```text
plugins/linux/amd64/codex-token-usage.so
plugins/windows/amd64/codex-token-usage.dll
plugins/darwin/arm64/codex-token-usage.dylib
```

Restart CLIProxyAPI after replacing the file.

## Configuration

The plugin is configured under:

```yaml
plugins:
  enabled: true
  configs:
    codex-token-usage:
      enabled: true
      priority: 120

      开启定时额度触发（不建议账号多的情况下开启）: false
      触发间隔分钟: 10
      触发模式: probe
      最大并发账号数: 1
      单账号超时秒数: 20
      单账号最小冷却分钟: 10

      同一个Session优先固定到同一个账号: true
      自动更新模型价格表: true
      模型价格更新间隔小时: 6
      模型价格表地址: https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json
      模型价格更新超时秒数: 20

      开启 Claude 订阅额度估算: true
      用量保留天数: 90
      额度触发记录保留天数: 30
      请求明细保留天数: 30

      provider_budgets_usd:
        "Codex · My Endpoint": 100.00

      开启账号保护调度（可能会影响缓存）: false
      Free 并发上限: 2
      Plus 并发上限: 5
      K12 并发上限: 5
      Team 并发上限: 5
      Pro 并发上限: 10
      Free 5 分钟 Token 上限: 2000000
      Plus 5 分钟 Token 上限: 8000000
      K12 5 分钟 Token 上限: 8000000
      Team 5 分钟 Token 上限: 8000000
      Pro 5 分钟 Token 上限: 12000000
      账号保护 Token 窗口秒数: 300
      账号保护预约超时秒数: 900
```

English config keys are also accepted:

```yaml
quota_trigger_enabled: false
quota_trigger_interval_minutes: 10
quota_trigger_mode: probe
quota_trigger_max_concurrency: 1
quota_trigger_timeout_seconds: 20
quota_trigger_min_account_cooldown_minutes: 10
scheduler_session_affinity_enabled: true
model_price_auto_update_enabled: true
model_price_update_interval_hours: 6
model_price_update_url: https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json
model_price_update_timeout_seconds: 20
claude_quota_enabled: true
usage_retention_days: 90
quota_trigger_retention_days: 30
request_detail_retention_days: 30
account_protection_enabled: false
account_protection_free_concurrency: 2
account_protection_plus_concurrency: 5
account_protection_k12_concurrency: 5
account_protection_team_concurrency: 5
account_protection_pro_concurrency: 10
account_protection_free_token_limit: 2000000
account_protection_plus_token_limit: 8000000
account_protection_k12_token_limit: 8000000
account_protection_team_token_limit: 8000000
account_protection_pro_token_limit: 12000000
account_protection_token_window_seconds: 300
account_protection_reservation_ttl_seconds: 900
```

Quota trigger defaults to off and is not recommended for large account pools. `probe` mode sends a real minimal Codex model request, so it can consume a small amount of tokens and may affect quota. Probe results are account-health inputs: 401 and 402 update invalid-auth state, 403 follows the same repeated-failure threshold as normal traffic, 429 creates an auto-ban, and a successful probe clears recovered state. Periodic probes skip active restrictions. A 429 becomes eligible again after its deadline or recovery. An older quota snapshot cannot clear a newer restriction. The legacy Chinese key `开启定时额度触发` and the legacy `quota` mode remain accepted for compatibility.

## Provider Operations and Budgets

- `GET /v0/management/plugins/codex-token-usage/provider-report?provider=<exact-provider-id>&window=24h&model_page=1&recent_page=1` requires CPA Management authentication. Use the exact `providers[].provider` value from the summary API. The response includes `totals`, `statuses`, hourly or daily `trend`, `models` (20 per page), `recent` (30 per page), page flags, and `budget`.
- Set a budget from the provider page or in CPA's `provider_budgets_usd` mapping; leave the amount blank in the dashboard to remove it. It is saved on the server and shared by all management clients. The dashboard patches a separate `provider_budget_usd.<exact provider ID>` field for each provider. This overrides its legacy mapping entry. A zero override removes that provider’s budget.
- Budgets use the CPA server's local calendar month regardless of the selected report window. The dashboard warns at 80% and marks the budget reached at 100%. Unpriced tokens are reported separately. Cost uses current model prices and retained usage; configure at least 31 days of usage retention to cover a full calendar month. Estimates are not upstream charges or balances. Budgets do not send requests or alerts and do not block traffic.

## One-shot quota-window activation

The dashboard action **Activate quota windows once** is independent of the periodic trigger and works while `quota_trigger_enabled` remains `false`:

1. Preview reads quota without model generation and lists every exact Codex auth record separately, including multiple seats with the same email.
2. The default decision requires an enabled, unexpired Codex credential with at least one explicitly reported quota window and every reported window completely fresh. An explicitly `null` window is absent and does not block another valid reported window; omitted presence, zero reported windows, contradictory values, positive usage/tokens, or a countdown shorter than the server-reported duration are not fresh eligibility.
3. Window names are opaque API slots, not duration promises: the UI shows each window's server-reported `limit_window_seconds`, `reset_after_seconds`, presence, usage, and reset time. For example, an account may report a seven-day `primary_window` and an explicitly null `secondary_window`.
4. After explicit acknowledgement, a confirmed run revalidates the exact auth identity and quota, reserves a stable cycle key, and sends one fixed compact Codex request per selected account. A fresh full-duration window's moving `reset_at` is not part of that key. A later fresh cycle becomes distinct either after a prior safe window boundary has passed or after durable valid observations show the guarded cycle active and then show every reported window full/fresh again. The active-to-fresh policy intentionally accepts one authoritative fresh server read after prior active evidence so event-driven or manual resets need not wait for a scheduled boundary. That refresh observation is persisted once on the predecessor, making its successor key stable across preview, run revalidation, restart, and definite pre-send retry. Repeated fresh reads cannot mint another successor; the successor must itself be observed active before a later fresh read can create another generation. An ambiguous send without active-to-fresh evidence or a safe elapsed boundary stays blocked rather than risking a duplicate.
5. The result reports `verified`, `partial`, `failed_before_send`, `sent_unknown`, or an explainable skip. Verification requires positive usage/tokens or a full-duration-to-shorter-countdown transition for every reported target window. Reset-time movement alone is not evidence, explicitly absent windows do not force `partial`, and ambiguous or partially verified sends are never retried automatically.

The request is the smallest fixed request currently used by this plugin; it is a real request and can consume a small amount of quota. The API does not enforce an exact one-token output, so this feature makes no exact-token-cost claim. Force recovery mode bypasses only the fresh-window decision and requires explicit auth indexes; it never bypasses disabled, expired, provider, identity, credential, unknown-presence, zero-window, contradictory-quota, or quota-read safety checks.

Management routes (all protected by CPA Management authentication) are:

```text
POST /v0/management/plugins/codex-token-usage/quota-activation/preview
GET  /v0/management/plugins/codex-token-usage/quota-activation/preview?id=<preview-id>
POST /v0/management/plugins/codex-token-usage/quota-activation/run
GET  /v0/management/plugins/codex-token-usage/quota-activation/run?id=<run-id>
```

Example preview body:

```json
{"force": false, "auth_indexes": []}
```

A completed preview returns a short-lived one-time confirmation token. Pass that token, the preview ID, and an explicit subset of preview-eligible auth indexes to the run endpoint. Preview/run state and cycle reservations are persisted in the plugin SQLite database. Credentials, internal auth IDs/file names, authorization headers, cookies, and raw upstream bodies are not returned; credentials, headers, cookies, and raw bodies are not persisted. A periodic trigger round and a one-shot run share an exclusion gate and cannot dispatch concurrently.

Rollback is local: disable/remove this plugin and restart CPA if required. This stops future actions but cannot undo a successful upstream request or its intended quota-window effect.

## Claude subscription quota

Anthropic reports a Claude subscription's usage only as a percentage per window (`anthropic-ratelimit-unified-5h-utilization`, `-7d-utilization`, and model-scoped windows such as `7d_sonnet`). CPA forwards these headers with every Claude usage record; the plugin stores a reading whenever a window's value or reset time changes, plus a heartbeat every ten minutes. It sends no extra upstream requests.

The **Claude pool** (open the Claude card on the home page; it reuses the account-pool page like the Codex and xAI pools) shows the 5h and 7d windows in the account table and a 7-day quota card. It and `GET /v0/management/plugins/codex-token-usage/claude-quota` relate each reading to the API-priced cost of the same login's requests since the window started:

```text
utilization% = (base + k × cache_read) / limit × 100
```

`base` is input, output and cache-write cost, `cache_read` is cache-hit cost. A request costs what it was billed at: the recorded cost and the dated rate it was charged at, whose cache-read price splits off the cache hits. Requests from before versioned billing use the saved pre-upgrade catalog, as the other pages do, and requests still waiting for a price count as unpriced. Two tiers are reported:

- **API price** fixes `k = 1`, so cache hits count at the API cache-read price.
- **Fitted cache price** solves for `k` by least squares over the moments the reported percentage stepped up, with one intercept per window cycle (or per part of one, see below). `k` is the share of the API cache-read price the subscription actually charges; it needs at least six steps and cycles in which the cache share varies, and reports a standard error and confidence.

Both tiers give the window limit, the current cycle's spend and the remaining amount. Fits use the last 28 days of request details, so a `request_detail_retention_days` below 28 shortens them. Windows scoped to something other than a model family (for example `7d_oi`) are shown without an estimate.

Use of the same login outside this CPA (signed in directly, or on claude.ai) raises the percentage with no request here to account for it, which would make the limit look smaller. The shortest unscoped window (5h) therefore screens its steps: it fits them in blocks of five by least absolute deviations, leaves out each block that rose more than three robust standard deviations, and at least one percentage point, above the median block, and refits the rest until nothing changes. The 7d and model-scoped windows, whose steps are too coarse to screen, leave out every step that overlaps a left-out 5h step or that no 5h step covers. The steps after a left-out one get an intercept of their own. Each tier reports `other_usd`, the current cycle's usage the requests here do not account for (utilization × limit − spend), and each window `screened_steps`; the pool shows the outside usage under the window. A stretch at the start or end of the 28 days in which 80% of the blocks are left out, lasting 12 hours and 20 steps, is kept instead: outside usage comes and goes, and a faster rate that holds that long is more likely a change for the change detection below.

Anthropic can change a window's limit or the price of cache hits at any time, and a fit over steps on both sides of such a change blends the two. Both tiers therefore fit only the steps after the most recent change, if one is found. A change is the split of the screened steps that best explains the residuals of one shared fit (a sup-Wald test). It counts once 20 steps have followed it, the statistic reaches 100, and the fit after it charges the steps since the change at least 10% more or less than the fit before it does. Slow drift in the traffic mix stays below that bar in simulations. The steps after a change are screened again against a fit of their own. The route reports a change as `change` (when it happened, the steps left out, the rate ratio and the earlier cache price), and the pool shows it under the window.

Disable sampling with `claude_quota_enabled: false` (or `开启 Claude 订阅额度估算: false`). Samples follow `usage_retention_days`.

## Model Price Table

The plugin includes a small built-in fallback price table. By default it also downloads and refreshes the full LiteLLM-style model price table from:

```text
https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json
```

The downloaded file is stored under the current CPA user's data directory:

```text
$HOME/.cli-proxy-api/plugins/codex-token-usage/model_prices.cache
```

The file is about 1.5 MB and is not bundled into release zips, so plugin binaries stay smaller and prices can be refreshed without rebuilding the plugin.

To override the location, set:

```bash
CPA_MODEL_PRICE_FILE=/path/to/model_prices.json
```

`CPA_TOKEN_USAGE_DIR` overrides the shared plugin data directory used by both `usage.db` and, unless `CPA_MODEL_PRICE_FILE` is set, `model_prices.cache`. The cache content is JSON, but the non-JSON extension prevents CPA from treating it as an authentication file. Existing plugin-owned `model_prices.json` files are migrated automatically. `CPA_CONFIG_PATH` (or the legacy `CPA_CONFIG_FILE`) overrides the CPA config path. Otherwise the plugin follows CPA's `-config` / `--config` process argument. Without either override, the canonical `$HOME/.cli-proxy-api/config.yaml` is preferred when present, followed by an existing `$HOME/config.yaml` or `config.yaml` in the process working directory; the final fallback remains `$HOME/.cli-proxy-api/config.yaml`.

## History and recovery

Request details are retained for 30 days by default. Completed local calendar days older than this threshold are grouped into daily account, provider, model, price-tier and status totals until the usage retention limit (default 90 days). Log exports show the earliest remaining request. Windows cutting through an archived day have day-level resolution. The last explicitly observed primary and secondary quota windows survive detail expiry.

If SQLite repair requires replacing the database, the backup and private recovery record are kept beside the database. The dashboard shows the history break, backup location, and recovery result after restarts. New usage continues in the replacement file. For a binary rollback across the archive migration, restore a matching pre-upgrade data snapshot or use an archive-aware version to read historical totals.

## Data Safety

- Access tokens, refresh tokens, id tokens, and API keys are not written to summary JSON, UI, alert output, or exports.
- Exported account labels that look like API keys are masked as `sk-****abcd`.
- Local alert data is generated inside summary/export responses only; this version does not send webhooks.
- Auth JSON files are read only for account identity, provider classification, quota trigger access, and replacement detection. Tokens are used in memory for trigger requests and are not written to summary/export data.
- For compatibility, the local usage database still retains raw client API keys for per-key statistics. Restrict direct access and backups accordingly. On Unix, new plugin data directories use `0700` and SQLite database files, sidecars, and new SQLite repair backups use `0600`. Existing directory permissions and Windows ACLs remain administrator-managed.
- CSV text cells that could be interpreted as spreadsheet formulas are prefixed with an apostrophe. `diagnostics.database.ingestion` exposes process-local counters for usage write failures and separate post-insert state update failures.

## Build

```bash
go test ./...
./build.sh
./package-release.sh dist
```

Release assets are named in the CLIProxyAPI plugin store format:

```text
codex-token-usage_0.1.58_linux_amd64.zip
codex-token-usage_0.1.58_linux_arm64.zip
codex-token-usage_0.1.58_windows_amd64.zip
codex-token-usage_0.1.58_darwin_amd64.zip
codex-token-usage_0.1.58_darwin_arm64.zip
checksums.txt
```

## Plugin Store Checklist

- Build and upload all required OS / architecture zip files.
- Include `checksums.txt`.
- Add screenshots for the Codex account pool, AI provider overview, and a selected AI endpoint page.
- Document default-off quota trigger behavior and real-probe token cost risk.
- Confirm `go test ./...` passes before publishing.

## Common Issues

- `未注册 / 未生效`: confirm the file is under the correct plugin directory and restart CLIProxyAPI.
- `401`: the auth JSON is invalid and will not be used until replaced or removed.
- `429`: the account is temporarily auto-banned until the observed reset time.
- Provider not visible: confirm the endpoint still exists in CPA config and refresh the dashboard.
- If the summary diagnostics report `providers.config_status: missing`, `unreadable` or `invalid`, set `CPA_CONFIG_PATH` in the CPA service to the absolute path of its readable YAML config. The value should point to the same file as CPA's `-config` argument. `partial` means a provider block could not be interpreted.
- An HTTP 402 is a failed request, not an observed quota percentage. Verify the error through the upstream provider's own dashboard or logs. Restarting or changing the plugin does not restore upstream service or balance.
- Price missing: check `model_prices.cache` status in the summary JSON and the model price update error if present.

## License

MIT
