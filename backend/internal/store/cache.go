package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"eerouter/internal/domain"
)

func (s *Store) InsertUsage(ctx context.Context, u *domain.UsageRecord) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO usage_records (request_id, virtual_account_id, virtual_account_name, virtual_model_id, virtual_model_name,
		 real_account_id, real_account_name, real_model_id, real_model_name, protocol, success, status_code,
		 prompt_tokens, completion_tokens, total_tokens, latency_ms, ttft_ms, attempt_count, error_message, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.RequestID, u.VirtualAccountID, u.VirtualAccountName, u.VirtualModelID, u.VirtualModelName,
		u.RealAccountID, u.RealAccountName, u.RealModelID, u.RealModelName, u.Protocol, boolInt(u.Success), u.StatusCode,
		u.PromptTokens, u.CompletionTokens, u.TotalTokens, u.LatencyMs, u.TTFTMs, u.AttemptCount, truncate(u.ErrorMessage, 500), u.CreatedAt)
	return err
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}

// CacheListFilter narrows cache record listings. Empty fields are ignored.
type CacheListFilter struct {
	Q        string
	Protocol string
	Status   string // "success" | "error" | ""
	From     *time.Time
	To       *time.Time
}

func (s *Store) cacheWhere(f CacheListFilter) (string, []any) {
	conds := []string{"1=1"}
	args := []any{}
	if f.Q != "" {
		p := likePattern(f.Q)
		conds = append(conds, "("+s.likeClause("request_id")+" OR "+s.likeClause("virtual_account_name")+" OR "+s.likeClause("virtual_model_name")+" OR "+s.likeClause("real_account_name")+" OR "+s.likeClause("real_model_name")+")")
		args = append(args, p, p, p, p, p)
	}
	if f.Protocol != "" {
		conds = append(conds, "protocol = ?")
		args = append(args, f.Protocol)
	}
	switch f.Status {
	case "success":
		conds = append(conds, "success = 1")
	case "error":
		conds = append(conds, "success = 0")
	}
	if f.From != nil {
		conds = append(conds, "created_at >= ?")
		args = append(args, f.From.UTC())
	}
	if f.To != nil {
		conds = append(conds, "created_at < ?")
		args = append(args, f.To.UTC())
	}
	return strings.Join(conds, " AND "), args
}

func (s *Store) CountCacheRecords(ctx context.Context, f CacheListFilter) (int64, error) {
	where, args := s.cacheWhere(f)
	var n int64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cache_records WHERE `+where, args...).Scan(&n)
	return n, err
}

const cacheMetaCols = `id, request_id, virtual_account_id, virtual_account_name, virtual_model_id, virtual_model_name,
	real_account_id, real_account_name, real_model_id, real_model_name, protocol, stream, status_code, success,
	prompt_tokens, completion_tokens, total_tokens, latency_ms, attempt_count,
	request_truncated, response_truncated,
	(request_body IS NOT NULL AND request_body <> '') AS has_request_body,
	(response_body IS NOT NULL AND response_body <> '') AS has_response_body,
	error_message, created_at`

func scanCacheMeta(sc interface{ Scan(...any) error }) (domain.CacheRecordMeta, error) {
	var m domain.CacheRecordMeta
	err := sc.Scan(&m.ID, &m.RequestID, &m.VirtualAccountID, &m.VirtualAccountName, &m.VirtualModelID, &m.VirtualModelName,
		&m.RealAccountID, &m.RealAccountName, &m.RealModelID, &m.RealModelName, &m.Protocol, &m.Stream, &m.StatusCode, &m.Success,
		&m.PromptTokens, &m.CompletionTokens, &m.TotalTokens, &m.LatencyMs, &m.AttemptCount,
		&m.RequestTruncated, &m.ResponseTruncated, &m.HasRequestBody, &m.HasResponseBody, &m.ErrorMessage, &m.CreatedAt)
	m.Source = "mysql"
	return m, err
}

func (s *Store) ListCacheRecords(ctx context.Context, f CacheListFilter, offset, size int) ([]domain.CacheRecordMeta, error) {
	where, args := s.cacheWhere(f)
	query := `SELECT ` + cacheMetaCols + ` FROM cache_records WHERE ` + where + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	args = append(args, size, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.CacheRecordMeta, 0)
	for rows.Next() {
		m, err := scanCacheMeta(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetCacheRecord(ctx context.Context, id string) (*domain.CacheRecord, error) {
	var r domain.CacheRecord
	var reqBody, respBody sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT id, request_id, virtual_account_id, virtual_account_name, virtual_model_id, virtual_model_name,
		 real_account_id, real_account_name, real_model_id, real_model_name, protocol, stream, status_code, success,
		 prompt_tokens, completion_tokens, total_tokens, latency_ms, attempt_count,
		 request_body, response_body, request_truncated, response_truncated, error_message, created_at
		 FROM cache_records WHERE id = ?`, id).
		Scan(&r.ID, &r.RequestID, &r.VirtualAccountID, &r.VirtualAccountName, &r.VirtualModelID, &r.VirtualModelName,
			&r.RealAccountID, &r.RealAccountName, &r.RealModelID, &r.RealModelName, &r.Protocol, &r.Stream, &r.StatusCode, &r.Success,
			&r.PromptTokens, &r.CompletionTokens, &r.TotalTokens, &r.LatencyMs, &r.AttemptCount,
			&reqBody, &respBody, &r.RequestTruncated, &r.ResponseTruncated, &r.ErrorMessage, &r.CreatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	r.RequestBody = reqBody.String
	r.ResponseBody = respBody.String
	return &r, nil
}

// InsertCacheRecords persists a batch idempotently (primary key = record id).
func (s *Store) InsertCacheRecords(ctx context.Context, records []domain.CacheRecord) error {
	if len(records) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx,
		`INSERT IGNORE INTO cache_records (id, request_id, virtual_account_id, virtual_account_name, virtual_model_id, virtual_model_name,
		 real_account_id, real_account_name, real_model_id, real_model_name, protocol, stream, status_code, success,
		 prompt_tokens, completion_tokens, total_tokens, latency_ms, attempt_count,
		 request_body, response_body, request_truncated, response_truncated, error_message, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i := range records {
		r := &records[i]
		req := sql.NullString{String: r.RequestBody, Valid: r.RequestBody != ""}
		resp := sql.NullString{String: r.ResponseBody, Valid: r.ResponseBody != ""}
		if _, err := stmt.ExecContext(ctx, r.ID, r.RequestID, r.VirtualAccountID, r.VirtualAccountName, r.VirtualModelID, r.VirtualModelName,
			r.RealAccountID, r.RealAccountName, r.RealModelID, r.RealModelName, r.Protocol, boolInt(r.Stream), r.StatusCode, boolInt(r.Success),
			r.PromptTokens, r.CompletionTokens, r.TotalTokens, r.LatencyMs, r.AttemptCount,
			req, resp, boolInt(r.RequestTruncated), boolInt(r.ResponseTruncated), truncate(r.ErrorMessage, 500), r.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteExpiredCacheRecords deletes at most limit rows older than cutoff and
// returns how many were removed.
func (s *Store) DeleteExpiredCacheRecords(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM cache_records WHERE created_at < ? ORDER BY created_at LIMIT ?`, cutoff.UTC(), limit)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

var _ = errors.Is
var _ = sql.ErrNoRows
