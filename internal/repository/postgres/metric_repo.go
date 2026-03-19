package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type MetricRepo struct {
	pool *pgxpool.Pool
}

func NewMetricRepo(pool *pgxpool.Pool) *MetricRepo {
	return &MetricRepo{pool: pool}
}

func (r *MetricRepo) List(ctx context.Context) ([]domain.Metric, error) {
	const q = `
		SELECT id, name, display_name, description, aggregation_type, event_type, property_key
		FROM metrics ORDER BY name`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Metric
	for rows.Next() {
		var m domain.Metric
		if err := rows.Scan(&m.ID, &m.Name, &m.DisplayName, &m.Description, &m.AggregationType, &m.EventType, &m.PropertyKey); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *MetricRepo) GetByName(ctx context.Context, name string) (*domain.Metric, error) {
	const q = `
		SELECT id, name, display_name, description, aggregation_type, event_type, property_key
		FROM metrics WHERE name = $1`
	var m domain.Metric
	err := r.pool.QueryRow(ctx, q, name).Scan(&m.ID, &m.Name, &m.DisplayName, &m.Description, &m.AggregationType, &m.EventType, &m.PropertyKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MetricRepo) Create(ctx context.Context, m *domain.Metric) error {
	const q = `
		INSERT INTO metrics (name, display_name, description, aggregation_type, event_type, property_key)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	var createdAt interface{}
	return r.pool.QueryRow(ctx, q, m.Name, m.DisplayName, m.Description, m.AggregationType, m.EventType, m.PropertyKey).
		Scan(&m.ID, &createdAt)
}

func (r *MetricRepo) Update(ctx context.Context, m *domain.Metric) error {
	const q = `
		UPDATE metrics SET display_name = $2, description = $3, aggregation_type = $4, event_type = $5, property_key = $6
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, q, m.ID, m.DisplayName, m.Description, m.AggregationType, m.EventType, m.PropertyKey)
	return err
}
