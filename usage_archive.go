package main

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

const reportDimensions = `provider, executor_type, model, alias, api_key, auth_id, auth_index, auth_type, source, service_tier, failed, status_code`
const reportTokens = `input_tokens, output_tokens, reasoning_tokens, cached_tokens, cache_read_tokens, cache_creation_tokens, total_tokens`
const reportMeasures = `request_count, latency_sum, latency_count, ttft_sum, ttft_count, slow_requests, slow_first, speed_tokens, speed_ms, last_request_at`
const validThroughput = `output_tokens > 0 AND max(latency_ms,ttft_ms)>=1000 AND NOT
 (latency_ms=ttft_ms AND output_tokens>=1000 AND max(latency_ms,ttft_ms)<5000)`
const rawReportRows = `SELECT id, requested_at, ` + reportDimensions + `, ` + reportTokens + `,
 1 AS request_count, max(latency_ms,0) AS latency_sum, latency_ms>0 AS latency_count,
 max(ttft_ms,0) AS ttft_sum, ttft_ms>0 AS ttft_count,
 latency_ms>=12000 AS slow_requests, ttft_ms>=3000 AS slow_first,
 CASE WHEN ` + validThroughput + ` THEN output_tokens ELSE 0 END AS speed_tokens,
 CASE WHEN ` + validThroughput + ` THEN max(latency_ms,ttft_ms) ELSE 0 END AS speed_ms,
 requested_at AS last_request_at FROM usage_events`

const archiveSchema = billingSchema + `
CREATE TABLE IF NOT EXISTS usage_daily (
 id INTEGER NOT NULL,
 requested_at INTEGER NOT NULL,
 provider TEXT NOT NULL, executor_type TEXT NOT NULL, model TEXT NOT NULL, alias TEXT NOT NULL, api_key TEXT NOT NULL, auth_id TEXT NOT NULL, auth_index TEXT NOT NULL, auth_type TEXT NOT NULL, source TEXT NOT NULL, service_tier TEXT NOT NULL,
 failed INTEGER NOT NULL, status_code INTEGER NOT NULL, input_tokens INTEGER NOT NULL, output_tokens INTEGER NOT NULL, reasoning_tokens INTEGER NOT NULL, cached_tokens INTEGER NOT NULL, cache_read_tokens INTEGER NOT NULL, cache_creation_tokens INTEGER NOT NULL, total_tokens INTEGER NOT NULL, request_count INTEGER NOT NULL, latency_sum INTEGER NOT NULL, latency_count INTEGER NOT NULL, ttft_sum INTEGER NOT NULL, ttft_count INTEGER NOT NULL, slow_requests INTEGER NOT NULL, slow_first INTEGER NOT NULL, speed_tokens INTEGER NOT NULL, speed_ms INTEGER NOT NULL, last_request_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_usage_daily_day ON usage_daily(requested_at);
CREATE VIEW IF NOT EXISTS usage_reporting AS ` + rawReportRows + ` UNION ALL
 SELECT id, requested_at, ` + reportDimensions + `, ` + reportTokens + `, ` + reportMeasures + ` FROM usage_daily;
CREATE TABLE IF NOT EXISTS credential_quota_history (
 provider TEXT NOT NULL,executor_type TEXT NOT NULL,auth_type TEXT NOT NULL,auth_id TEXT NOT NULL,
 auth_index TEXT NOT NULL,source TEXT NOT NULL,slot INTEGER NOT NULL,
 id INTEGER NOT NULL, requested_at INTEGER NOT NULL, used REAL NOT NULL, reset_at INTEGER,
 PRIMARY KEY(provider,executor_type,auth_type,auth_id,auth_index,source,slot)
) WITHOUT ROWID;
`

func archiveCutoff(now time.Time, days int) int64 {
	day := now.AddDate(0, 0, -days)
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location()).Unix()
}

func retainUsage(ctx context.Context, db *sql.DB, now time.Time, detailDays, usageDays int) (int64, error) {
	if detailDays <= 0 || detailDays > usageDays {
		detailDays = usageDays
	}
	detailCutoff := archiveCutoff(now, detailDays)
	usageCutoff := archiveCutoff(now, usageDays)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, slot := range []struct {
		number int
		name   string
	}{{1, "primary"}, {2, "secondary"}} {
		used, reset := slot.name+"_used_percent", slot.name+"_reset_at"
		query := `INSERT INTO credential_quota_history
 SELECT provider,executor_type,auth_type,auth_id,auth_index,source,?,id,requested_at,used,reset_at FROM (
 SELECT provider,executor_type,auth_type,auth_id,auth_index,source,id,requested_at,` + used + ` AS used,` + reset + ` AS reset_at,
 row_number() OVER (PARTITION BY provider,executor_type,auth_type,auth_id,auth_index,source ORDER BY requested_at DESC,id DESC) AS latest
 FROM usage_events WHERE requested_at<? AND ` + used + ` BETWEEN 0 AND 100
 AND ((failed=0 AND (status_code=0 OR status_code BETWEEN 200 AND 299)) OR status_code=429)
 ) WHERE latest=1 ON CONFLICT DO UPDATE SET id=excluded.id,requested_at=excluded.requested_at,
 used=excluded.used,reset_at=excluded.reset_at WHERE (excluded.requested_at,excluded.id)>(credential_quota_history.requested_at,credential_quota_history.id)`
		if _, err = tx.ExecContext(ctx, query, slot.number, detailCutoff); err != nil {
			return 0, err
		}
	}
	// Keep pending measurements individually addressable for a later dated quote.
	groupBy := "day," + reportDimensions + ",context_category,bill_status,bill_rate,CASE WHEN bill_status IN ('pending','missing_usage') THEN id END"
	day := "CAST(strftime('%s',requested_at,'unixepoch','localtime','start of day','utc') AS INTEGER)"
	if _, err = tx.ExecContext(ctx, "CREATE TEMP TABLE IF NOT EXISTS archive_bill(id INTEGER PRIMARY KEY,cost REAL); DELETE FROM archive_bill"); err != nil {
		return 0, err
	}
	raw := " FROM (" + rawReportRows + ") u LEFT JOIN usage_context c ON c.event_id=u.id LEFT JOIN usage_bill b ON b.event_id=u.id "
	if _, err = tx.ExecContext(ctx, "INSERT INTO archive_bill SELECT min(id),sum(b.cost) "+raw+" WHERE requested_at>=? AND requested_at<? AND b.event_id IS NOT NULL GROUP BY "+day+",u."+strings.ReplaceAll(reportDimensions, ", ", ",u.")+",coalesce(c.category,''),b.status,b.rate,CASE WHEN b.status IN ('pending','missing_usage') THEN id END", usageCutoff, detailCutoff); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO usage_daily
 SELECT MIN(id), `+day+` AS day,
 `+reportDimensions+`, SUM(input_tokens), SUM(output_tokens), SUM(reasoning_tokens), SUM(cached_tokens), SUM(cache_read_tokens), SUM(cache_creation_tokens), SUM(total_tokens),
 SUM(request_count), SUM(latency_sum), SUM(latency_count), SUM(ttft_sum), SUM(ttft_count), SUM(slow_requests), SUM(slow_first), SUM(speed_tokens), SUM(speed_ms), MAX(last_request_at)
 FROM (SELECT u.*,coalesce(c.category,'') AS context_category,coalesce(b.status,'legacy') AS bill_status,coalesce(b.rate,0) AS bill_rate`+raw+`) WHERE requested_at>=? AND requested_at<? GROUP BY `+groupBy, usageCutoff, detailCutoff); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE usage_bill SET cost=a.cost FROM archive_bill a WHERE usage_bill.event_id=a.id`); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM usage_bill WHERE event_id IN(SELECT id FROM usage_events WHERE requested_at<? UNION ALL SELECT id FROM usage_daily WHERE requested_at<?) AND event_id NOT IN(SELECT id FROM archive_bill)`, detailCutoff, usageCutoff); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM usage_daily WHERE requested_at<?", usageCutoff); err != nil {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM usage_events WHERE requested_at<?", detailCutoff)
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM usage_execution_ids WHERE requested_at<?", usageCutoff); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM usage_context WHERE event_id NOT IN (SELECT id FROM usage_events UNION ALL SELECT id FROM usage_daily)`); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE usage_context SET detail='' WHERE detail<>'' AND event_id IN (SELECT id FROM usage_daily)"); err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return count, tx.Commit()
}
