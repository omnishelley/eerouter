package store

import (
	"context"

	"eerouter/internal/domain"
)

func (s *Store) rmSelect() string {
	return `SELECT rm.id, rm.real_account_id, ra.name, rm.model_id, rm.context_window, rm.max_output_tokens, rm.description, ` +
		s.boolCol("rm.enabled") + `, rm.created_at, rm.updated_at,
	(SELECT COUNT(*) FROM virtual_model_targets t WHERE t.real_model_id = rm.id) AS mapping_count
	FROM real_models rm JOIN real_accounts ra ON ra.id = rm.real_account_id`
}

func scanRealModel(sc interface{ Scan(...any) error }) (domain.RealModel, error) {
	var m domain.RealModel
	err := sc.Scan(&m.ID, &m.RealAccountID, &m.AccountName, &m.ModelID, &m.ContextWindow, &m.MaxOutputTokens, &m.Description, &m.Enabled, &m.CreatedAt, &m.UpdatedAt, &m.MappingCount)
	return m, err
}

func (s *Store) ListRealModels(ctx context.Context, accountID int64, q string, page, size int) ([]domain.RealModel, int64, error) {
	where := "1=1"
	args := []any{}
	if accountID > 0 {
		where += " AND rm.real_account_id = ?"
		args = append(args, accountID)
	}
	if q != "" {
		where += " AND (" + s.likeClause("rm.model_id") + " OR " + s.likeClause("ra.name") + " OR " + s.likeClause("rm.description") + ")"
		p := likePattern(q)
		args = append(args, p, p, p)
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM real_models rm JOIN real_accounts ra ON ra.id = rm.real_account_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := s.rmSelect() + ` WHERE ` + where + ` ORDER BY rm.id DESC LIMIT ? OFFSET ?`
	args = append(args, size, (page-1)*size)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.RealModel, 0)
	for rows.Next() {
		m, err := scanRealModel(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, m)
	}
	return items, total, rows.Err()
}

func (s *Store) GetRealModel(ctx context.Context, id int64) (*domain.RealModel, error) {
	row := s.db.QueryRowContext(ctx, s.rmSelect()+` WHERE rm.id = ?`, id)
	m, err := scanRealModel(row)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

func (s *Store) CreateRealModel(ctx context.Context, m *domain.RealModel) error {
	ts := now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO real_models (real_account_id, model_id, context_window, max_output_tokens, description, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.RealAccountID, m.ModelID, m.ContextWindow, m.MaxOutputTokens, m.Description, boolInt(m.Enabled), ts, ts)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	m.ID, _ = res.LastInsertId()
	m.CreatedAt, m.UpdatedAt = ts, ts
	return nil
}

func (s *Store) UpdateRealModel(ctx context.Context, m *domain.RealModel) error {
	ts := now()
	_, err := s.db.ExecContext(ctx,
		`UPDATE real_models SET model_id = ?, context_window = ?, max_output_tokens = ?, description = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		m.ModelID, m.ContextWindow, m.MaxOutputTokens, m.Description, boolInt(m.Enabled), ts, m.ID)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	m.UpdatedAt = ts
	return nil
}

func (s *Store) DeleteRealModel(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM real_models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) RealAccountExists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM real_accounts WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

func (s *Store) RealModelExists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM real_models WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}
