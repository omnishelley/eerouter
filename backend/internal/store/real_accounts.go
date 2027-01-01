package store

import (
	"context"
	"time"

	"eerouter/internal/domain"
)

func (s *Store) raCols() string {
	return `ra.id, ra.name, ra.api_key, ra.openai_base_url, ` + s.boolCol("ra.openai_enabled") +
		`, ra.anthropic_base_url, ` + s.boolCol("ra.anthropic_enabled") + `, ra.description, ` +
		s.boolCol("ra.enabled") + `, ra.created_at, ra.updated_at`
}

func realAccountDest(a *domain.RealAccount) []any {
	return []any{&a.ID, &a.Name, &a.APIKey, &a.OpenAIBaseURL, &a.OpenAIEnabled, &a.AnthropicBaseURL, &a.AnthropicEnabled, &a.Description, &a.Enabled, &a.CreatedAt, &a.UpdatedAt}
}

func scanRealAccount(sc interface{ Scan(...any) error }) (domain.RealAccount, error) {
	var a domain.RealAccount
	err := sc.Scan(realAccountDest(&a)...)
	return a, err
}

// scanRealAccountCounted scans the base columns plus model_count and total_tokens.
func scanRealAccountCounted(sc interface{ Scan(...any) error }) (domain.RealAccount, error) {
	var a domain.RealAccount
	dest := append(realAccountDest(&a), &a.ModelCount, &a.TotalTokens)
	err := sc.Scan(dest...)
	return a, err
}

func (s *Store) ListRealAccounts(ctx context.Context, q string, page, size int) ([]domain.RealAccount, int64, error) {
	where := "1=1"
	args := []any{}
	if q != "" {
		where += " AND (" + s.likeClause("ra.name") + " OR " + s.likeClause("ra.description") + ")"
		p := likePattern(q)
		args = append(args, p, p)
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM real_accounts ra WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := `SELECT ` + s.raCols() + `,
		(SELECT COUNT(*) FROM real_models rm WHERE rm.real_account_id = ra.id) AS model_count,
		COALESCE((SELECT SUM(u.total_tokens) FROM usage_records u WHERE u.real_account_id = ra.id), 0) AS total_tokens
		FROM real_accounts ra WHERE ` + where + ` ORDER BY ra.id DESC LIMIT ? OFFSET ?`
	args = append(args, size, (page-1)*size)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.RealAccount, 0)
	for rows.Next() {
		a, err := scanRealAccountCounted(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}

func (s *Store) GetRealAccount(ctx context.Context, id int64) (*domain.RealAccount, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+s.raCols()+`,
		 (SELECT COUNT(*) FROM real_models rm WHERE rm.real_account_id = ra.id),
		 COALESCE((SELECT SUM(u.total_tokens) FROM usage_records u WHERE u.real_account_id = ra.id), 0)
		 FROM real_accounts ra WHERE ra.id = ?`, id)
	a, err := scanRealAccountCounted(row)
	if err != nil {
		return nil, mapErr(err)
	}
	return &a, nil
}

func (s *Store) CreateRealAccount(ctx context.Context, a *domain.RealAccount) error {
	ts := now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO real_accounts (name, api_key, openai_base_url, openai_enabled, anthropic_base_url, anthropic_enabled, description, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Name, a.APIKey, a.OpenAIBaseURL, boolInt(a.OpenAIEnabled), a.AnthropicBaseURL, boolInt(a.AnthropicEnabled), a.Description, boolInt(a.Enabled), ts, ts)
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

func (s *Store) UpdateRealAccount(ctx context.Context, a *domain.RealAccount) error {
	ts := now()
	_, err := s.db.ExecContext(ctx,
		`UPDATE real_accounts SET name = ?, api_key = ?, openai_base_url = ?, openai_enabled = ?, anthropic_base_url = ?, anthropic_enabled = ?, description = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		a.Name, a.APIKey, a.OpenAIBaseURL, boolInt(a.OpenAIEnabled), a.AnthropicBaseURL, boolInt(a.AnthropicEnabled), a.Description, boolInt(a.Enabled), ts, a.ID)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	a.UpdatedAt = ts
	return nil
}

// DeleteRealAccount removes the account; its real models and their mappings
// cascade. Callers should invoke CleanDanglingRuleTargets afterwards.
func (s *Store) DeleteRealAccount(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM real_accounts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

var _ = time.UTC
