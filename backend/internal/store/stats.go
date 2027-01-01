package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"eerouter/internal/domain"
)

type StatsSummary struct {
	Requests         int64   `json:"requests"`
	Successes        int64   `json:"successes"`
	Errors           int64   `json:"errors"`
	SuccessRate      float64 `json:"success_rate"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
}

type TrendPoint struct {
	Date             string `json:"date"`
	Requests         int64  `json:"requests"`
	Successes        int64  `json:"successes"`
	Errors           int64  `json:"errors"`
	PromptTokens     int64  `json:"prompt_tokens"`
	CompletionTokens int64  `json:"completion_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
}

type BreakdownRow struct {
	EntityID         int64   `json:"entity_id"`
	EntityName       string  `json:"entity_name"`
	ParentName       string  `json:"parent_name"`
	Requests         int64   `json:"requests"`
	Successes        int64   `json:"successes"`
	Errors           int64   `json:"errors"`
	SuccessRate      float64 `json:"success_rate"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
}

type ProtocolShareRow struct {
	Protocol string `json:"protocol"`
	Requests int64  `json:"requests"`
	Tokens   int64  `json:"total_tokens"`
}

func rate(success, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(success) / float64(total)
}

// Summarize aggregates usage in [start, end).
func (s *Store) Summarize(ctx context.Context, start, end time.Time) (StatsSummary, error) {
	var out StatsSummary
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(success),0), COALESCE(SUM(prompt_tokens),0), COALESCE(SUM(completion_tokens),0),
		 COALESCE(SUM(total_tokens),0), COALESCE(AVG(CASE WHEN success = 1 THEN latency_ms END), 0)
		 FROM usage_records WHERE created_at >= ? AND created_at < ?`, start.UTC(), end.UTC()).
		Scan(&out.Requests, &out.Successes, &out.PromptTokens, &out.CompletionTokens, &out.TotalTokens, &out.AvgLatencyMs)
	if err != nil {
		return out, err
	}
	out.Errors = out.Requests - out.Successes
	out.SuccessRate = rate(out.Successes, out.Requests)
	return out, nil
}

// Trend returns daily buckets in the given UTC offset (whole hours).
func (s *Store) Trend(ctx context.Context, start, end time.Time, utcOffsetHours int) ([]TrendPoint, error) {
	var dayExpr string
	if s.sqlite {
		dayExpr = fmt.Sprintf("strftime('%%Y-%%m-%%d', created_at, '%+d hours')", utcOffsetHours)
	} else {
		dayExpr = fmt.Sprintf("DATE_FORMAT(DATE_ADD(created_at, INTERVAL %d HOUR), '%%Y-%%m-%%d')", utcOffsetHours)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+dayExpr+` AS d, COUNT(*), COALESCE(SUM(success),0), COALESCE(SUM(prompt_tokens),0),
		 COALESCE(SUM(completion_tokens),0), COALESCE(SUM(total_tokens),0)
		 FROM usage_records WHERE created_at >= ? AND created_at < ? GROUP BY d ORDER BY d ASC`, start.UTC(), end.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TrendPoint, 0)
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.Date, &p.Requests, &p.Successes, &p.PromptTokens, &p.CompletionTokens, &p.TotalTokens); err != nil {
			return nil, err
		}
		p.Errors = p.Requests - p.Successes
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) ProtocolShare(ctx context.Context, start, end time.Time) ([]ProtocolShareRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT protocol, COUNT(*), COALESCE(SUM(total_tokens),0) FROM usage_records
		 WHERE created_at >= ? AND created_at < ? GROUP BY protocol ORDER BY COUNT(*) DESC`, start.UTC(), end.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ProtocolShareRow, 0)
	for rows.Next() {
		var p ProtocolShareRow
		if err := rows.Scan(&p.Protocol, &p.Requests, &p.Tokens); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type dimSpec struct {
	idExpr, nameExpr, parentExpr, filter string
}

var dimSpecs = map[string]dimSpec{
	"virtual_account": {
		idExpr: "virtual_account_id", nameExpr: "virtual_account_name", parentExpr: "''", filter: "virtual_account_id > 0",
	},
	"virtual_model": {
		idExpr: "virtual_model_id", nameExpr: "virtual_model_name", parentExpr: "virtual_account_name", filter: "virtual_model_id > 0",
	},
	"real_account": {
		idExpr: "real_account_id", nameExpr: "real_account_name", parentExpr: "''", filter: "real_account_id > 0",
	},
	"real_model": {
		idExpr: "real_model_id", nameExpr: "real_model_name", parentExpr: "real_account_name", filter: "real_model_id > 0",
	},
}

// ValidDimension reports whether dim is one of the four supported usage dimensions.
func ValidDimension(dim string) bool {
	_, ok := dimSpecs[dim]
	return ok
}

// UsageByDimension aggregates usage per entity for the usage statistics page.
// limit <= 0 means no limit. q filters entity names and parent names.
func (s *Store) UsageByDimension(ctx context.Context, dim string, start, end time.Time, q string, limit int) ([]BreakdownRow, error) {
	spec, ok := dimSpecs[dim]
	if !ok {
		return nil, fmt.Errorf("unknown dimension %q", dim)
	}
	nameMax := "COALESCE(MAX(" + spec.nameExpr + "), '')"
	parentMax := "COALESCE(MAX(" + spec.parentExpr + "), '')"
	where := "created_at >= ? AND created_at < ? AND " + spec.filter
	args := []any{start.UTC(), end.UTC()}
	if q != "" {
		p := likePattern(q)
		where += " AND (" + s.likeClause(spec.nameExpr) + " OR " + s.likeClause(spec.parentExpr) + ")"
		args = append(args, p, p)
	}
	query := `SELECT ` + spec.idExpr + ` AS eid, ` + nameMax + `, ` + parentMax + `,
		COUNT(*), COALESCE(SUM(success),0), COALESCE(SUM(prompt_tokens),0), COALESCE(SUM(completion_tokens),0),
		COALESCE(SUM(total_tokens),0), COALESCE(AVG(CASE WHEN success = 1 THEN latency_ms END),0)
		FROM usage_records WHERE ` + where + ` GROUP BY ` + spec.idExpr + `
		ORDER BY SUM(total_tokens) DESC, COUNT(*) DESC, eid ASC`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	return s.queryBreakdown(ctx, query, args...)
}

func (s *Store) queryBreakdown(ctx context.Context, query string, args ...any) ([]BreakdownRow, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BreakdownRow, 0)
	for rows.Next() {
		var r BreakdownRow
		if err := rows.Scan(&r.EntityID, &r.EntityName, &r.ParentName, &r.Requests, &r.Successes,
			&r.PromptTokens, &r.CompletionTokens, &r.TotalTokens, &r.AvgLatencyMs); err != nil {
			return nil, err
		}
		r.Errors = r.Requests - r.Successes
		r.SuccessRate = rate(r.Successes, r.Requests)
		out = append(out, r)
	}
	return out, rows.Err()
}

// RecentUsage returns the newest usage records for the dashboard feed.
func (s *Store) RecentUsage(ctx context.Context, limit int) ([]domain.UsageRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, request_id, virtual_account_id, virtual_account_name, virtual_model_id, virtual_model_name,
		 real_account_id, real_account_name, real_model_id, real_model_name, protocol, `+s.boolCol("success")+`, status_code,
		 prompt_tokens, completion_tokens, total_tokens, latency_ms, ttft_ms, attempt_count, error_message, created_at
		 FROM usage_records ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.UsageRecord, 0)
	for rows.Next() {
		var u domain.UsageRecord
		if err := rows.Scan(&u.ID, &u.RequestID, &u.VirtualAccountID, &u.VirtualAccountName, &u.VirtualModelID, &u.VirtualModelName,
			&u.RealAccountID, &u.RealAccountName, &u.RealModelID, &u.RealModelName, &u.Protocol, &u.Success, &u.StatusCode,
			&u.PromptTokens, &u.CompletionTokens, &u.TotalTokens, &u.LatencyMs, &u.TTFTMs, &u.AttemptCount, &u.ErrorMessage, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

var _ = sql.ErrNoRows

// UsageEntity is a distinct entity that appears in usage_records for one dimension.
type UsageEntity struct {
	EntityID   int64  `json:"entity_id"`
	EntityName string `json:"entity_name"`
	ParentName string `json:"parent_name"`
}

// UsageEntities lists entities that have at least one usage record for the given
// dimension, including entities that have since been deleted (their names are
// denormalized on usage_records).
func (s *Store) UsageEntities(ctx context.Context, dim string) ([]UsageEntity, error) {
	spec, ok := dimSpecs[dim]
	if !ok {
		return nil, fmt.Errorf("unknown dimension %q", dim)
	}
	query := `SELECT ` + spec.idExpr + ` AS eid, COALESCE(MAX(` + spec.nameExpr + `), ''), COALESCE(MAX(` + spec.parentExpr + `), '')
		FROM usage_records WHERE ` + spec.filter + ` GROUP BY ` + spec.idExpr + `
		ORDER BY MAX(` + spec.nameExpr + `) ASC, eid ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]UsageEntity, 0)
	for rows.Next() {
		var e UsageEntity
		if err := rows.Scan(&e.EntityID, &e.EntityName, &e.ParentName); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UsageCleanupFilter selects usage records strictly before Before, optionally
// narrowed to one entity of one dimension (Dimension == "" means all records).
type UsageCleanupFilter struct {
	Before    time.Time
	Dimension string
	EntityID  int64
}

func (s *Store) usageCleanupWhere(f UsageCleanupFilter) (string, []any, error) {
	where := "created_at < ?"
	args := []any{f.Before.UTC()}
	if f.Dimension != "" {
		spec, ok := dimSpecs[f.Dimension]
		if !ok {
			return "", nil, fmt.Errorf("unknown dimension %q", f.Dimension)
		}
		where += " AND " + spec.filter + " AND " + spec.idExpr + " = ?"
		args = append(args, f.EntityID)
	}
	return where, args, nil
}

// CountUsageBefore counts usage records matching the cleanup filter.
func (s *Store) CountUsageBefore(ctx context.Context, f UsageCleanupFilter) (int64, error) {
	where, args, err := s.usageCleanupWhere(f)
	if err != nil {
		return 0, err
	}
	var n int64
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM usage_records WHERE `+where, args...).Scan(&n)
	return n, err
}

// DeleteUsageBefore removes usage records matching the cleanup filter and
// returns the number of deleted rows.
func (s *Store) DeleteUsageBefore(ctx context.Context, f UsageCleanupFilter) (int64, error) {
	where, args, err := s.usageCleanupWhere(f)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM usage_records WHERE `+where, args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}
