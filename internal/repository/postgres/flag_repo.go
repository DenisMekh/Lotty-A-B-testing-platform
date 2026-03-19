package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type FlagRepo struct {
	pool *pgxpool.Pool
}

func NewFlagRepo(pool *pgxpool.Pool) *FlagRepo {
	return &FlagRepo{pool: pool}
}

func (r *FlagRepo) Create(ctx context.Context, f *domain.FeatureFlag) error {
	defaultJSON, err := json.Marshal(f.DefaultValue)
	if err != nil {
		return err
	}

	const q = `
		INSERT INTO feature_flags (key, value_type, default_value, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	err = r.pool.QueryRow(ctx, q, f.Key, f.ValueType, defaultJSON, f.Description).
		Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if IsUniqueViolation(err) {
			return fmt.Errorf("%w: флаг с таким ключом уже существует", domain.ErrAlreadyExists)
		}
		return err
	}
	return nil
}

func (r *FlagRepo) GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	const q = `
		SELECT id, key, value_type, default_value::text, description, created_at, updated_at
		FROM feature_flags WHERE key = $1`

	var f domain.FeatureFlag
	var raw string
	err := r.pool.QueryRow(ctx, q, key).
		Scan(&f.ID, &f.Key, &f.ValueType, &raw, &f.Description, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(raw), &f.DefaultValue); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FlagRepo) GetByKeys(ctx context.Context, keys []string) ([]domain.FeatureFlag, error) {
	if len(keys) == 0 {
		return make([]domain.FeatureFlag, 0), nil
	}
	const q = `
		SELECT id, key, value_type, default_value::text, description, created_at, updated_at
		FROM feature_flags WHERE key = ANY($1)`
	rows, err := r.pool.Query(ctx, q, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	flags := make([]domain.FeatureFlag, 0)
	for rows.Next() {
		var f domain.FeatureFlag
		var raw string
		if err := rows.Scan(&f.ID, &f.Key, &f.ValueType, &raw, &f.Description, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &f.DefaultValue); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}
	return flags, rows.Err()
}

func (r *FlagRepo) List(ctx context.Context) ([]domain.FeatureFlag, error) {
	const q = `
		SELECT id, key, value_type, default_value::text, description, created_at, updated_at
		FROM feature_flags ORDER BY created_at`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	flags := make([]domain.FeatureFlag, 0)
	for rows.Next() {
		var f domain.FeatureFlag
		var raw string
		if err := rows.Scan(&f.ID, &f.Key, &f.ValueType, &raw, &f.Description, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &f.DefaultValue); err != nil {
			return nil, err
		}
		flags = append(flags, f)
	}
	return flags, rows.Err()
}

func (r *FlagRepo) UpdateDefault(ctx context.Context, key string, defaultValue interface{}) error {
	raw, err := json.Marshal(defaultValue)
	if err != nil {
		return err
	}

	const q = `
		UPDATE feature_flags SET default_value = $1, updated_at = NOW()
		WHERE key = $2`

	tag, err := r.pool.Exec(ctx, q, raw, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *FlagRepo) Update(ctx context.Context, f *domain.FeatureFlag) error {
	defaultJSON, err := json.Marshal(f.DefaultValue)
	if err != nil {
		return err
	}
	const q = `
		UPDATE feature_flags SET description = $1, value_type = $2, default_value = $3, updated_at = NOW()
		WHERE key = $4`
	tag, err := r.pool.Exec(ctx, q, f.Description, f.ValueType, defaultJSON, f.Key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *FlagRepo) Delete(ctx context.Context, key string) error {
	const q = `DELETE FROM feature_flags WHERE key = $1`
	tag, err := r.pool.Exec(ctx, q, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
