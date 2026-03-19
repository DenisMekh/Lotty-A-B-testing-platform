package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type ReviewRepo struct {
	pool *pgxpool.Pool
}

func NewReviewRepo(pool *pgxpool.Pool) *ReviewRepo {
	return &ReviewRepo{pool: pool}
}

func (r *ReviewRepo) Create(ctx context.Context, rev *domain.Review) error {
	const q = `
		INSERT INTO reviews (experiment_id, reviewer_id, decision, comment)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q, rev.ExperimentID, rev.ReviewerID, rev.Decision, rev.Comment).
		Scan(&rev.ID, &rev.CreatedAt)
}

func (r *ReviewRepo) ListByExperiment(ctx context.Context, experimentID string) ([]domain.Review, error) {
	const q = `
		SELECT id, experiment_id, reviewer_id, decision, comment, created_at
		FROM reviews WHERE experiment_id = $1 ORDER BY created_at`
	rows, err := r.pool.Query(ctx, q, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Review
	for rows.Next() {
		var rev domain.Review
		var comment *string
		if err := rows.Scan(&rev.ID, &rev.ExperimentID, &rev.ReviewerID, &rev.Decision, &comment, &rev.CreatedAt); err != nil {
			return nil, err
		}
		if comment != nil {
			rev.Comment = *comment
		}
		list = append(list, rev)
	}
	return list, rows.Err()
}

func (r *ReviewRepo) CountApprovedByExperiment(ctx context.Context, experimentID string) (int, error) {
	const q = `SELECT COUNT(*) FROM reviews WHERE experiment_id = $1 AND decision = 'approved'`
	var n int
	err := r.pool.QueryRow(ctx, q, experimentID).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

func (r *ReviewRepo) DeleteByExperiment(ctx context.Context, experimentID string) error {
	const q = `DELETE FROM reviews WHERE experiment_id = $1`
	_, err := r.pool.Exec(ctx, q, experimentID)
	return err
}
