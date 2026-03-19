package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type GuardrailRepo struct {
	pool *pgxpool.Pool
}

func NewGuardrailRepo(pool *pgxpool.Pool) *GuardrailRepo {
	return &GuardrailRepo{pool: pool}
}

func (r *GuardrailRepo) GetByID(ctx context.Context, id string) (*domain.GuardrailRule, error) {
	const q = `
		SELECT id, experiment_id, metric_key, threshold, window_minutes, action, created_at
		FROM guardrail_rules WHERE id = $1`
	var gr domain.GuardrailRule
	err := r.pool.QueryRow(ctx, q, id).Scan(&gr.ID, &gr.ExperimentID, &gr.MetricKey, &gr.Threshold, &gr.WindowMinutes, &gr.Action, &gr.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &gr, nil
}

func (r *GuardrailRepo) ListByExperiment(ctx context.Context, experimentID string) ([]domain.GuardrailRule, error) {
	const q = `
		SELECT id, experiment_id, metric_key, threshold, window_minutes, action, created_at
		FROM guardrail_rules WHERE experiment_id = $1 ORDER BY created_at`
	rows, err := r.pool.Query(ctx, q, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.GuardrailRule
	for rows.Next() {
		var gr domain.GuardrailRule
		if err := rows.Scan(&gr.ID, &gr.ExperimentID, &gr.MetricKey, &gr.Threshold, &gr.WindowMinutes, &gr.Action, &gr.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, gr)
	}
	return list, rows.Err()
}

func (r *GuardrailRepo) ListRulesForRunningExperiments(ctx context.Context) ([]domain.GuardrailRule, error) {
	const q = `
		SELECT gr.id, gr.experiment_id, gr.metric_key, gr.threshold, gr.window_minutes, gr.action, gr.created_at
		FROM guardrail_rules gr
		JOIN experiments e ON e.id = gr.experiment_id AND e.status = 'running'
		WHERE e.guardrail_rollback = false
		ORDER BY gr.experiment_id`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.GuardrailRule
	for rows.Next() {
		var gr domain.GuardrailRule
		if err := rows.Scan(&gr.ID, &gr.ExperimentID, &gr.MetricKey, &gr.Threshold, &gr.WindowMinutes, &gr.Action, &gr.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, gr)
	}
	return list, rows.Err()
}

func (r *GuardrailRepo) Create(ctx context.Context, gr *domain.GuardrailRule) error {
	const q = `
		INSERT INTO guardrail_rules (experiment_id, metric_key, threshold, window_minutes, action)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q, gr.ExperimentID, gr.MetricKey, gr.Threshold, gr.WindowMinutes, gr.Action).
		Scan(&gr.ID, &gr.CreatedAt)
}

func (r *GuardrailRepo) CreateTrigger(ctx context.Context, t *domain.GuardrailTrigger) error {
	const q = `
		INSERT INTO guardrail_triggers (guardrail_rule_id, experiment_id, metric_key, threshold, actual_value, window_minutes, action_taken)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, triggered_at`
	return r.pool.QueryRow(ctx, q, t.GuardrailRuleID, t.ExperimentID, t.MetricKey, t.Threshold, t.ActualValue, t.WindowMinutes, t.ActionTaken).
		Scan(&t.ID, &t.TriggeredAt)
}

func (r *GuardrailRepo) Update(ctx context.Context, gr *domain.GuardrailRule) error {
	const q = `
		UPDATE guardrail_rules SET metric_key = $1, threshold = $2, window_minutes = $3, action = $4
		WHERE id = $5`
	tag, err := r.pool.Exec(ctx, q, gr.MetricKey, gr.Threshold, gr.WindowMinutes, gr.Action, gr.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *GuardrailRepo) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM guardrail_rules WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *GuardrailRepo) ListTriggersByExperiment(ctx context.Context, experimentID string) ([]domain.GuardrailTrigger, error) {
	const q = `
		SELECT id, guardrail_rule_id, experiment_id, metric_key, threshold, actual_value, window_minutes, action_taken, triggered_at
		FROM guardrail_triggers WHERE experiment_id = $1 ORDER BY triggered_at DESC`
	rows, err := r.pool.Query(ctx, q, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.GuardrailTrigger
	for rows.Next() {
		var t domain.GuardrailTrigger
		if err := rows.Scan(&t.ID, &t.GuardrailRuleID, &t.ExperimentID, &t.MetricKey, &t.Threshold, &t.ActualValue, &t.WindowMinutes, &t.ActionTaken, &t.TriggeredAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}
