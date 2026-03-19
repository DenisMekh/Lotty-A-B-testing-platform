package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type EventTypeRepo struct {
	pool *pgxpool.Pool
}

func NewEventTypeRepo(pool *pgxpool.Pool) *EventTypeRepo {
	return &EventTypeRepo{pool: pool}
}

func (r *EventTypeRepo) Create(ctx context.Context, et *domain.EventType) error {
	requiredJSON, _ := json.Marshal(et.RequiredFields)
	validationsJSON, _ := json.Marshal(et.FieldValidations)
	const q = `
		INSERT INTO event_types (name, display_name, description, required_fields, field_validations, requires_exposure, is_exposure)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`
	return r.pool.QueryRow(ctx, q,
		et.Name, et.DisplayName, et.Description, requiredJSON, validationsJSON,
		et.RequiresExposure, et.IsExposure).
		Scan(&et.ID, &et.CreatedAt, &et.UpdatedAt)
}

func (r *EventTypeRepo) GetByName(ctx context.Context, name string) (*domain.EventType, error) {
	const q = `
		SELECT id, name, display_name, description, required_fields::text, field_validations::text,
			requires_exposure, is_exposure, archived, created_at, updated_at
		FROM event_types
		WHERE name = $1 AND NOT archived`
	var et domain.EventType
	var requiredRaw, validationsRaw string
	err := r.pool.QueryRow(ctx, q, name).Scan(
		&et.ID, &et.Name, &et.DisplayName, &et.Description,
		&requiredRaw, &validationsRaw,
		&et.RequiresExposure, &et.IsExposure, &et.Archived,
		&et.CreatedAt, &et.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(requiredRaw), &et.RequiredFields); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(validationsRaw), &et.FieldValidations); err != nil {
		return nil, err
	}
	return &et, nil
}

func (r *EventTypeRepo) List(ctx context.Context) ([]domain.EventType, error) {
	const q = `
		SELECT id, name, display_name, description, required_fields::text, field_validations::text,
			requires_exposure, is_exposure, archived, created_at, updated_at
		FROM event_types
		WHERE NOT archived
		ORDER BY name`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.EventType
	for rows.Next() {
		var et domain.EventType
		var requiredRaw, validationsRaw string
		if err := rows.Scan(
			&et.ID, &et.Name, &et.DisplayName, &et.Description,
			&requiredRaw, &validationsRaw,
			&et.RequiresExposure, &et.IsExposure, &et.Archived,
			&et.CreatedAt, &et.UpdatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(requiredRaw), &et.RequiredFields)
		_ = json.Unmarshal([]byte(validationsRaw), &et.FieldValidations)
		list = append(list, et)
	}
	return list, rows.Err()
}
