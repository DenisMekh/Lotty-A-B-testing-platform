package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type EventRepo struct {
	pool *pgxpool.Pool
}

func NewEventRepo(pool *pgxpool.Pool) *EventRepo {
	return &EventRepo{pool: pool}
}

func (r *EventRepo) Save(ctx context.Context, e *domain.Event) error {
	propsJSON, _ := json.Marshal(e.Properties)
	const q = `
		INSERT INTO events (id, event_type, decision_id, subject_id, properties, event_timestamp, attribution_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING
		RETURNING received_at, created_at`
	err := r.pool.QueryRow(ctx, q,
		e.ID, e.EventType, e.DecisionID, e.SubjectID, propsJSON, e.EventTimestamp, e.AttributionStatus).
		Scan(&e.ReceivedAt, &e.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w", domain.ErrDuplicateEvent)
		}
		return err
	}
	return nil
}

func (r *EventRepo) Exists(ctx context.Context, id string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM events WHERE id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, q, id).Scan(&exists)
	return exists, err
}

func (r *EventRepo) HasExposureForDecision(ctx context.Context, decisionID string) (bool, error) {
	const q = `
		SELECT EXISTS(
			SELECT 1 FROM events e
			JOIN event_types et ON et.name = e.event_type AND et.is_exposure = true
			WHERE e.decision_id = $1
		)`
	var exists bool
	err := r.pool.QueryRow(ctx, q, decisionID).Scan(&exists)
	return exists, err
}

func (r *EventRepo) MarkAttributed(ctx context.Context, decisionID string) error {
	const q = `
		UPDATE events
		SET attribution_status = 'attributed'
		WHERE decision_id = $1 AND attribution_status = 'pending'`
	_, err := r.pool.Exec(ctx, q, decisionID)
	return err
}

func (r *EventRepo) MarkRejected(ctx context.Context, decisionID string) error {
	const q = `
		UPDATE events
		SET attribution_status = 'rejected'
		WHERE decision_id = $1 AND attribution_status = 'pending'`
	_, err := r.pool.Exec(ctx, q, decisionID)
	return err
}

func (r *EventRepo) GetPendingByDecision(ctx context.Context, decisionID string) ([]domain.Event, error) {
	const q = `
		SELECT id, event_type, decision_id, subject_id, properties::text, event_timestamp, received_at, attribution_status, created_at
		FROM events
		WHERE decision_id = $1 AND attribution_status = 'pending'
		ORDER BY event_timestamp`
	rows, err := r.pool.Query(ctx, q, decisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Event
	for rows.Next() {
		var e domain.Event
		var propsRaw string
		if err := rows.Scan(&e.ID, &e.EventType, &e.DecisionID, &e.SubjectID, &propsRaw,
			&e.EventTimestamp, &e.ReceivedAt, &e.AttributionStatus, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(propsRaw), &e.Properties)
		if e.Properties == nil {
			e.Properties = make(map[string]interface{})
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *EventRepo) DecisionExists(ctx context.Context, decisionID string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM decisions WHERE id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, q, decisionID).Scan(&exists)
	return exists, err
}

func (r *EventRepo) CountAttributedByExperimentAndType(ctx context.Context, experimentID string, eventType string, since time.Time) (int, error) {
	const q = `
		SELECT COUNT(*)
		FROM events e
		JOIN decisions d ON d.id = e.decision_id AND d.experiment_id = $1
		WHERE e.event_type = $2 AND e.attribution_status = 'attributed' AND e.event_timestamp >= $3`
	var count int
	err := r.pool.QueryRow(ctx, q, experimentID, eventType, since).Scan(&count)
	return count, err
}

func (r *EventRepo) GetAttributedLatencyValuesByExperiment(ctx context.Context, experimentID string, since time.Time) ([]float64, error) {
	const q = `
		SELECT (e.properties->>'value')::float
		FROM events e
		JOIN decisions d ON d.id = e.decision_id AND d.experiment_id = $1
		WHERE e.event_type = 'latency' AND e.attribution_status = 'attributed'
			AND e.event_timestamp >= $2 AND e.properties ? 'value'`
	rows, err := r.pool.Query(ctx, q, experimentID, since)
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
