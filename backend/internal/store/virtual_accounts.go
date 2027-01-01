package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"eerouter/internal/domain"
)

func (s *Store) vaCols() string {
	return `va.id, va.name, va.api_key, va.description, ` + s.boolCol("va.enabled") + `, va.created_at, va.updated_at`
}

func virtualAccountDest(a *domain.VirtualAccount) []any {
	return []any{&a.ID, &a.Name, &a.APIKey, &a.Description, &a.Enabled, &a.CreatedAt, &a.UpdatedAt}
}

func scanVirtualAccount(sc interface{ Scan(...any) error }) (domain.VirtualAccount, error) {
	var a domain.VirtualAccount
	err := sc.Scan(virtualAccountDest(&a)...)
	return a, err
}

// scanVirtualAccountCounted scans the base columns plus model_count and total_tokens.
func scanVirtualAccountCounted(sc interface{ Scan(...any) error }) (domain.VirtualAccount, error) {
	var a domain.VirtualAccount
	dest := append(virtualAccountDest(&a), &a.ModelCount, &a.TotalTokens)
	err := sc.Scan(dest...)
	return a, err
}

func (s *Store) ListVirtualAccounts(ctx context.Context, q string, page, size int) ([]domain.VirtualAccount, int64, error) {
	where := "1=1"
	args := []any{}
	if q != "" {
		where += " AND (" + s.likeClause("va.name") + " OR " + s.likeClause("va.description") + ")"
		p := likePattern(q)
		args = append(args, p, p)
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM virtual_accounts va WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := `SELECT ` + s.vaCols() + `,
		(SELECT COUNT(*) FROM virtual_models vm WHERE vm.virtual_account_id = va.id) AS model_count,
		COALESCE((SELECT SUM(u.total_tokens) FROM usage_records u WHERE u.virtual_account_id = va.id), 0) AS total_tokens
		FROM virtual_accounts va WHERE ` + where + ` ORDER BY va.id DESC LIMIT ? OFFSET ?`
	args = append(args, size, (page-1)*size)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.VirtualAccount, 0)
	for rows.Next() {
		a, err := scanVirtualAccountCounted(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}

func (s *Store) GetVirtualAccount(ctx context.Context, id int64) (*domain.VirtualAccount, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+s.vaCols()+` FROM virtual_accounts va WHERE va.id = ?`, id)
	a, err := scanVirtualAccount(row)
	if err != nil {
		return nil, mapErr(err)
	}
	return &a, nil
}

// GetVirtualAccountByKey returns the account owning apiKey, enabled or not.
func (s *Store) GetVirtualAccountByKey(ctx context.Context, apiKey string) (*domain.VirtualAccount, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+s.vaCols()+` FROM virtual_accounts va WHERE va.api_key = ?`, apiKey)
	a, err := scanVirtualAccount(row)
	if err != nil {
		return nil, mapErr(err)
	}
	return &a, nil
}

func (s *Store) VirtualAccountKeyExists(ctx context.Context, key string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM virtual_accounts WHERE api_key = ?`, key).Scan(&n)
	return n > 0, err
}

func (s *Store) CreateVirtualAccount(ctx context.Context, a *domain.VirtualAccount) error {
	ts := now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO virtual_accounts (name, api_key, description, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		a.Name, a.APIKey, a.Description, boolInt(a.Enabled), ts, ts)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	a.ID, _ = res.LastInsertId()
	a.CreatedAt, a.UpdatedAt = ts, ts
	return nil
}

// conflictFor returns ErrConflict for unique-key violations so callers can
// translate into a friendly message depending on which field collided.
func conflictFor(err error) error {
	return &ConflictError{Err: err}
}

// ConflictError wraps a duplicate-key error while preserving ErrConflict semantics.
type ConflictError struct{ Err error }

func (e *ConflictError) Error() string { return e.Err.Error() }
func (e *ConflictError) Unwrap() error { return ErrConflict }

func (s *Store) UpdateVirtualAccount(ctx context.Context, a *domain.VirtualAccount) error {
	ts := now()
	res, err := s.db.ExecContext(ctx,
		`UPDATE virtual_accounts SET name = ?, description = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		a.Name, a.Description, boolInt(a.Enabled), ts, a.ID)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := s.GetVirtualAccount(ctx, a.ID); err != nil {
			return err
		}
	}
	a.UpdatedAt = ts
	return nil
}

func (s *Store) UpdateVirtualAccountKey(ctx context.Context, id int64, key string) error {
	ts := now()
	res, err := s.db.ExecContext(ctx, `UPDATE virtual_accounts SET api_key = ?, updated_at = ? WHERE id = ?`, key, ts, id)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteVirtualAccount(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM virtual_accounts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetSetting / SetSetting back small JSON configuration blobs such as cache capture settings.
func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT v FROM settings WHERE k = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	query := `INSERT INTO settings (k, v, updated_at) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE v = VALUES(v), updated_at = VALUES(updated_at)`
	if s.sqlite {
		query = `INSERT INTO settings (k, v, updated_at) VALUES (?, ?, ?) ON CONFLICT(k) DO UPDATE SET v = excluded.v, updated_at = excluded.updated_at`
	}
	_, err := s.db.ExecContext(ctx, query, key, value, now())
	return err
}

// Exists helpers used for validating references.
func (s *Store) VirtualAccountExists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM virtual_accounts WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

var _ = time.UTC
