package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type ConflictAuditRepo struct {
	pool *pgxpool.Pool
}

func NewConflictAuditRepo(pool *pgxpool.Pool) *ConflictAuditRepo {
	return &ConflictAuditRepo{pool: pool}
}

func (r *ConflictAuditRepo) Insert(ctx context.Context, e *domain.ConflictAuditEntry) error {
	payloadJSON, _ := json.Marshal(e.Payload)
	loserIDs := e.LoserExperimentIDs
	if loserIDs == nil {
		loserIDs = []string{}
	}
	const q = `
		INSERT INTO conflict_audit (decision_id, subject_id, domain, winner_experiment_id, loser_experiment_ids, policy, reason, payload)
		VALUES ($1::uuid, $2, $3, $4::uuid, $5, $6, $7, $8)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q,
		e.DecisionID, e.SubjectID, e.Domain, e.WinnerExperimentID, loserIDs,
		e.Policy, e.Reason, payloadJSON).
		Scan(&e.ID, &e.CreatedAt)
}
