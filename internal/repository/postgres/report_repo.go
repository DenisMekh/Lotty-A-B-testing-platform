package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepo struct {
	pool *pgxpool.Pool
}

func NewReportRepo(pool *pgxpool.Pool) *ReportRepo {
	return &ReportRepo{pool: pool}
}

func (r *ReportRepo) CountUniqueSubjectsByVariant(ctx context.Context, experimentID, variantID string, from, to time.Time) (int, error) {
	const q = `
		SELECT COUNT(DISTINCT d.subject_id)
		FROM events e
		JOIN decisions d ON d.id = e.decision_id AND d.experiment_id = $1 AND d.variant_id = $2
		JOIN event_types et ON et.name = e.event_type AND et.is_exposure = true
		WHERE e.attribution_status = 'attributed'
			AND e.event_timestamp >= $3 AND e.event_timestamp < $4`
	var count int
	err := r.pool.QueryRow(ctx, q, experimentID, variantID, from, to).Scan(&count)
	return count, err
}

func (r *ReportRepo) CountAttributedEventsByVariant(ctx context.Context, experimentID, variantID, eventType string, from, to time.Time) (int, error) {
	const q = `
		SELECT COUNT(*)
		FROM events e
		JOIN decisions d ON d.id = e.decision_id AND d.experiment_id = $1 AND d.variant_id = $2
		WHERE e.event_type = $3 AND e.attribution_status = 'attributed'
			AND e.event_timestamp >= $4 AND e.event_timestamp < $5`
	var count int
	err := r.pool.QueryRow(ctx, q, experimentID, variantID, eventType, from, to).Scan(&count)
	return count, err
}

func (r *ReportRepo) GetAttributedLatencyValuesByVariant(ctx context.Context, experimentID, variantID string, from, to time.Time) ([]float64, error) {
	const q = `
		SELECT (e.properties->>'value')::float
		FROM events e
		JOIN decisions d ON d.id = e.decision_id AND d.experiment_id = $1 AND d.variant_id = $2
		WHERE e.event_type = 'latency' AND e.attribution_status = 'attributed'
			AND e.event_timestamp >= $3 AND e.event_timestamp < $4 AND e.properties ? 'value'`
	rows, err := r.pool.Query(ctx, q, experimentID, variantID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []float64
	for rows.Next() {
		var v *float64
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		if v != nil {
			values = append(values, *v)
		}
	}
	return values, rows.Err()
}
