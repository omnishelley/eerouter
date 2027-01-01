package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"eerouter/internal/domain"
)

func (s *Store) vmCols() string {
	return `vm.id, vm.virtual_account_id, va.name, vm.model_id, vm.context_window, vm.max_output_tokens, vm.routing_mode, vm.routing_strategy, vm.routing_rules, ` +
		s.boolCol("vm.rule_fallback") + `, vm.description, ` + s.boolCol("vm.enabled") + `, vm.created_at, vm.updated_at`
}

func decodeRules(raw []byte) ([]domain.RoutingRule, error) {
	rules := make([]domain.RoutingRule, 0)
	if len(raw) == 0 || string(raw) == "null" {
		return rules, nil
	}
	if err := json.Unmarshal(raw, &rules); err != nil {
		return nil, err
	}
	if rules == nil {
		rules = make([]domain.RoutingRule, 0)
	}
	for i := range rules {
		if rules[i].Targets == nil {
			rules[i].Targets = []int64{}
		}
	}
	return rules, nil
}

func scanVirtualModel(sc interface{ Scan(...any) error }, withCount bool) (domain.VirtualModel, error) {
	var m domain.VirtualModel
	var rulesRaw []byte
	dest := []any{&m.ID, &m.VirtualAccountID, &m.VirtualAccountName, &m.ModelID, &m.ContextWindow, &m.MaxOutputTokens, &m.RoutingMode, &m.RoutingStrategy, &rulesRaw, &m.RuleFallback, &m.Description, &m.Enabled, &m.CreatedAt, &m.UpdatedAt}
	if withCount {
		dest = append(dest, &m.TargetCount)
	}
	if err := sc.Scan(dest...); err != nil {
		return m, err
	}
	rules, err := decodeRules(rulesRaw)
	if err != nil {
		return m, err
	}
	m.RoutingRules = rules
	return m, nil
}

func (s *Store) ListVirtualModels(ctx context.Context, accountID int64, q string, page, size int) ([]domain.VirtualModel, int64, error) {
	where := "1=1"
	args := []any{}
	if accountID > 0 {
		where += " AND vm.virtual_account_id = ?"
		args = append(args, accountID)
	}
	if q != "" {
		where += " AND (" + s.likeClause("vm.model_id") + " OR " + s.likeClause("va.name") + " OR " + s.likeClause("vm.description") + ")"
		p := likePattern(q)
		args = append(args, p, p, p)
	}
	var total int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM virtual_models vm JOIN virtual_accounts va ON va.id = vm.virtual_account_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := `SELECT ` + s.vmCols() + `,
		(SELECT COUNT(*) FROM virtual_model_targets t WHERE t.virtual_model_id = vm.id) AS target_count
		FROM virtual_models vm JOIN virtual_accounts va ON va.id = vm.virtual_account_id WHERE ` + where + ` ORDER BY vm.id DESC LIMIT ? OFFSET ?`
	args = append(args, size, (page-1)*size)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.VirtualModel, 0)
	for rows.Next() {
		m, err := scanVirtualModel(rows, true)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, m)
	}
	return items, total, rows.Err()
}

func (s *Store) GetVirtualModel(ctx context.Context, id int64) (*domain.VirtualModel, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+s.vmCols()+`, (SELECT COUNT(*) FROM virtual_model_targets t WHERE t.virtual_model_id = vm.id)
		 FROM virtual_models vm JOIN virtual_accounts va ON va.id = vm.virtual_account_id WHERE vm.id = ?`, id)
	m, err := scanVirtualModel(row, true)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

// GetVirtualModelByAccountAndModel is used by the gateway; it returns the
// model regardless of its enabled flag so callers can distinguish "disabled"
// from "not found".
func (s *Store) GetVirtualModelByAccountAndModel(ctx context.Context, accountID int64, modelID string) (*domain.VirtualModel, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+s.vmCols()+`, (SELECT COUNT(*) FROM virtual_model_targets t WHERE t.virtual_model_id = vm.id)
		 FROM virtual_models vm JOIN virtual_accounts va ON va.id = vm.virtual_account_id
		 WHERE vm.virtual_account_id = ? AND vm.model_id = ?`, accountID, modelID)
	m, err := scanVirtualModel(row, true)
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

func normalizeRouting(m *domain.VirtualModel) {
	if !domain.ValidRoutingMode(m.RoutingMode) {
		m.RoutingMode = domain.RoutingModePreset
	}
	if !domain.ValidStrategy(m.RoutingStrategy) {
		m.RoutingStrategy = domain.StrategyPriority
	}
	if m.RoutingRules == nil {
		m.RoutingRules = make([]domain.RoutingRule, 0)
	}
}

func (s *Store) CreateVirtualModel(ctx context.Context, m *domain.VirtualModel) error {
	normalizeRouting(m)
	rulesJSON, err := json.Marshal(m.RoutingRules)
	if err != nil {
		return err
	}
	ts := now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO virtual_models (virtual_account_id, model_id, context_window, max_output_tokens, routing_mode, routing_strategy, routing_rules, rule_fallback, description, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.VirtualAccountID, m.ModelID, m.ContextWindow, m.MaxOutputTokens, m.RoutingMode, m.RoutingStrategy, string(rulesJSON), boolInt(m.RuleFallback), m.Description, boolInt(m.Enabled), ts, ts)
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

func (s *Store) UpdateVirtualModel(ctx context.Context, m *domain.VirtualModel) error {
	normalizeRouting(m)
	rulesJSON, err := json.Marshal(m.RoutingRules)
	if err != nil {
		return err
	}
	ts := now()
	_, err = s.db.ExecContext(ctx,
		`UPDATE virtual_models SET model_id = ?, context_window = ?, max_output_tokens = ?, routing_mode = ?, routing_strategy = ?, routing_rules = ?, rule_fallback = ?, description = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		m.ModelID, m.ContextWindow, m.MaxOutputTokens, m.RoutingMode, m.RoutingStrategy, string(rulesJSON), boolInt(m.RuleFallback), m.Description, boolInt(m.Enabled), ts, m.ID)
	if err != nil {
		if isDuplicate(err) {
			return conflictFor(err)
		}
		return err
	}
	m.UpdatedAt = ts
	return nil
}

func (s *Store) DeleteVirtualModel(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM virtual_models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

var _ = sql.ErrNoRows
var _ = time.UTC

// ListEnabledVirtualModelsByAccount returns enabled virtual models for the
// /v1/models endpoint ordered by model id.
func (s *Store) ListEnabledVirtualModelsByAccount(ctx context.Context, accountID int64) ([]domain.VirtualModel, error) {
	query := `SELECT ` + s.vmCols() + ` FROM virtual_models vm JOIN virtual_accounts va ON va.id = vm.virtual_account_id
		WHERE vm.virtual_account_id = ? AND vm.enabled = 1 ORDER BY vm.model_id ASC`
	rows, err := s.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.VirtualModel, 0)
	for rows.Next() {
		m, err := scanVirtualModel(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
