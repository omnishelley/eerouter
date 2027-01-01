package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"eerouter/internal/domain"
)

func (s *Store) targetSelect() string {
	return `SELECT t.id, t.virtual_model_id, t.real_model_id, t.priority, t.weight, ` + s.boolCol("t.enabled") + `, t.created_at, t.updated_at,
	rm.real_account_id, rm.model_id, rm.context_window, rm.max_output_tokens, ` + s.boolCol("rm.enabled") + `,
	ra.name, ` + s.boolCol("ra.enabled") + `, ` + s.boolCol("ra.openai_enabled") + `, ` + s.boolCol("ra.anthropic_enabled") + `, ra.openai_base_url, ra.anthropic_base_url, ra.api_key
	FROM virtual_model_targets t
	JOIN real_models rm ON rm.id = t.real_model_id
	JOIN real_accounts ra ON ra.id = rm.real_account_id`
}

func scanTarget(sc interface{ Scan(...any) error }) (domain.Target, error) {
	var t domain.Target
	err := sc.Scan(&t.ID, &t.VirtualModelID, &t.RealModelID, &t.Priority, &t.Weight, &t.Enabled, &t.CreatedAt, &t.UpdatedAt,
		&t.RealAccountID, &t.ModelID, &t.ContextWindow, &t.MaxOutputTokens, &t.RealModelEnabled,
		&t.RealAccountName, &t.RealAccountEnabled, &t.OpenAIEnabled, &t.AnthropicEnabled, &t.OpenAIBaseURL, &t.AnthropicBaseURL, &t.RealAccountAPIKey)
	return t, err
}

func (s *Store) ListTargets(ctx context.Context, virtualModelID int64) ([]domain.Target, error) {
	rows, err := s.db.QueryContext(ctx, s.targetSelect()+` WHERE t.virtual_model_id = ? ORDER BY t.priority ASC, t.id ASC`, virtualModelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Target, 0)
	for rows.Next() {
		t, err := scanTarget(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTarget(ctx context.Context, id int64) (*domain.Target, error) {
	t, err := scanTarget(s.db.QueryRowContext(ctx, s.targetSelect()+` WHERE t.id = ?`, id))
	if err != nil {
		return nil, mapErr(err)
	}
	return &t, nil
}

type TargetInput struct {
	RealModelID int64
	Priority    int
	Weight      int
	Enabled     bool
}

// AddTargets inserts one or more real-model mappings for a virtual model in a
// single transaction. The caller validates numeric ranges and enabled flags.
func (s *Store) AddTargets(ctx context.Context, virtualModelID int64, inputs []TargetInput) error {
	if len(inputs) == 0 {
		return errors.New("没有要添加的映射")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM virtual_models WHERE id = ?`, virtualModelID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return ErrNotFound
	}
	ts := now()
	seen := make(map[int64]bool, len(inputs))
	for _, in := range inputs {
		if seen[in.RealModelID] {
			continue
		}
		seen[in.RealModelID] = true
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM real_models WHERE id = ?`, in.RealModelID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		_, err := tx.ExecContext(ctx,
			"INSERT INTO virtual_model_targets (virtual_model_id, real_model_id, `priority`, weight, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			virtualModelID, in.RealModelID, in.Priority, in.Weight, boolInt(in.Enabled), ts, ts)
		if err != nil {
			if isDuplicate(err) {
				return conflictFor(err)
			}
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateTarget(ctx context.Context, id int64, priority, weight int, enabled bool) error {
	ts := now()
	res, err := s.db.ExecContext(ctx,
		"UPDATE virtual_model_targets SET `priority` = ?, weight = ?, enabled = ?, updated_at = ? WHERE id = ?",
		priority, weight, boolInt(enabled), ts, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var cnt int
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM virtual_model_targets WHERE id = ?`, id).Scan(&cnt)
		if err != nil {
			return err
		}
		if cnt == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// DeleteTarget removes a mapping and prunes it from any routing rules that referenced it.
func (s *Store) DeleteTarget(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM virtual_model_targets WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return s.CleanDanglingRuleTargets(ctx)
}

// CleanDanglingRuleTargets removes target ids that no longer exist (for
// example after a real model, real account or mapping was deleted) from every
// virtual model's routing rules.
func (s *Store) CleanDanglingRuleTargets(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, routing_rules FROM virtual_models WHERE routing_rules IS NOT NULL`)
	if err != nil {
		return err
	}
	type vmRules struct {
		id    int64
		rules []domain.RoutingRule
	}
	var all []vmRules
	for rows.Next() {
		var id int64
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		rules, err := decodeRules(raw)
		if err != nil || len(rules) == 0 {
			continue
		}
		all = append(all, vmRules{id: id, rules: rules})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, vr := range all {
		trows, err := s.db.QueryContext(ctx, `SELECT id FROM virtual_model_targets WHERE virtual_model_id = ?`, vr.id)
		if err != nil {
			return err
		}
		valid := make(map[int64]bool)
		for trows.Next() {
			var tid int64
			if err := trows.Scan(&tid); err != nil {
				trows.Close()
				return err
			}
			valid[tid] = true
		}
		trows.Close()
		changed := false
		for i := range vr.rules {
			kept := make([]int64, 0, len(vr.rules[i].Targets))
			for _, tid := range vr.rules[i].Targets {
				if valid[tid] {
					kept = append(kept, tid)
				} else {
					changed = true
				}
			}
			vr.rules[i].Targets = kept
		}
		if !changed {
			continue
		}
		raw, err := json.Marshal(vr.rules)
		if err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE virtual_models SET routing_rules = ?, updated_at = ? WHERE id = ?`, string(raw), now(), vr.id); err != nil {
			return err
		}
	}
	return nil
}

var _ = sql.ErrNoRows
