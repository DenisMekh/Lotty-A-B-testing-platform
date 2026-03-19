package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type DecisionRepo struct {
	pool *pgxpool.Pool
}

func NewDecisionRepo(pool *pgxpool.Pool) *DecisionRepo {
	return &DecisionRepo{pool: pool}
}

func (r *DecisionRepo) Save(ctx context.Context, d *domain.DecisionRecord) error {
	const q = `
		INSERT INTO decisions (subject_id, flag_key, experiment_id, variant_id, config_version, reason)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q,
		d.SubjectID, d.FlagKey, d.ExperimentID, d.VariantID, d.ConfigVersion, d.Reason).
		Scan(&d.ID, &d.CreatedAt)
}

// Идемпотентность: ищем существующее решение для субъекта+флага с той же версией конфигурации
func (r *DecisionRepo) GetBySubjectAndFlag(ctx context.Context, subjectID, flagKey string, configVersion int) (*domain.DecisionRecord, error) {
	const q = `
		SELECT id, subject_id, flag_key, experiment_id, variant_id, config_version, reason, created_at
		FROM decisions
		WHERE subject_id = $1 AND flag_key = $2 AND config_version = $3
		ORDER BY created_at DESC LIMIT 1`
	var d domain.DecisionRecord
	err := r.pool.QueryRow(ctx, q, subjectID, flagKey, configVersion).
		Scan(&d.ID, &d.SubjectID, &d.FlagKey, &d.ExperimentID, &d.VariantID,
			&d.ConfigVersion, &d.Reason, &d.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DecisionRepo) CountActiveBySubject(ctx context.Context, subjectID string) (int, error) {
	const q = `
		SELECT COUNT(DISTINCT experiment_id) FROM decisions
		WHERE subject_id = $1 AND experiment_id IS NOT NULL
			AND experiment_id IN (SELECT id FROM experiments WHERE status IN ('running', 'paused'))`
	var count int
	err := r.pool.QueryRow(ctx, q, subjectID).Scan(&count)
	return count, err
}

func (r *DecisionRepo) GetLastParticipation(ctx context.Context, subjectID string) (*domain.DecisionRecord, error) {
	const q = `
		SELECT id, subject_id, flag_key, experiment_id, variant_id, config_version, reason, created_at
		FROM decisions
		WHERE subject_id = $1 AND experiment_id IS NOT NULL
		ORDER BY created_at DESC LIMIT 1`
	var d domain.DecisionRecord
	err := r.pool.QueryRow(ctx, q, subjectID).
		Scan(&d.ID, &d.SubjectID, &d.FlagKey, &d.ExperimentID, &d.VariantID,
			&d.ConfigVersion, &d.Reason, &d.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}
