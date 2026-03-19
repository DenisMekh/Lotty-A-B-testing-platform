package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type ApproverGroupRepo struct {
	pool *pgxpool.Pool
}

func NewApproverGroupRepo(pool *pgxpool.Pool) *ApproverGroupRepo {
	return &ApproverGroupRepo{pool: pool}
}

func (r *ApproverGroupRepo) GetByExperimenterID(ctx context.Context, experimenterID string) (*domain.ApproverGroup, error) {
	const q = `
		SELECT id, experimenter_id, min_approvals, created_at
		FROM approver_groups WHERE experimenter_id = $1`
	var g domain.ApproverGroup
	err := r.pool.QueryRow(ctx, q, experimenterID).
		Scan(&g.ID, &g.ExperimenterID, &g.MinApprovals, &g.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ids, err := r.getApproverIDs(ctx, g.ID)
	if err != nil {
		return nil, err
	}
	g.ApproverIDs = ids
	return &g, nil
}

func (r *ApproverGroupRepo) getApproverIDs(ctx context.Context, groupID string) ([]string, error) {
	const q = `SELECT approver_id FROM approver_group_members WHERE group_id = $1`
	rows, err := r.pool.Query(ctx, q, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *ApproverGroupRepo) Create(ctx context.Context, g *domain.ApproverGroup) error {
	const q = `
		INSERT INTO approver_groups (experimenter_id, min_approvals)
		VALUES ($1, $2)
		RETURNING id, created_at`
	if err := r.pool.QueryRow(ctx, q, g.ExperimenterID, g.MinApprovals).
		Scan(&g.ID, &g.CreatedAt); err != nil {
		return err
	}
	return r.SetMembers(ctx, g.ID, g.ApproverIDs)
}

func (r *ApproverGroupRepo) Update(ctx context.Context, g *domain.ApproverGroup) error {
	const q = `UPDATE approver_groups SET min_approvals = $1 WHERE id = $2`
	tag, err := r.pool.Exec(ctx, q, g.MinApprovals, g.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return r.SetMembers(ctx, g.ID, g.ApproverIDs)
}

func (r *ApproverGroupRepo) SetMembers(ctx context.Context, groupID string, approverIDs []string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM approver_group_members WHERE group_id = $1`, groupID); err != nil {
		return err
	}
	for _, aid := range approverIDs {
		if _, err := r.pool.Exec(ctx, `INSERT INTO approver_group_members (group_id, approver_id) VALUES ($1, $2)`, groupID, aid); err != nil {
			return err
		}
	}
	return nil
}
