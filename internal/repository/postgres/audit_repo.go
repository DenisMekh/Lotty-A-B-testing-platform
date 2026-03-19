package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type AuditRepo struct {
	pool *pgxpool.Pool
}

func NewAuditRepo(pool *pgxpool.Pool) *AuditRepo {
	return &AuditRepo{pool: pool}
}

func (r *AuditRepo) Create(ctx context.Context, e *domain.AuditEntry) error {
	detailsJSON, _ := json.Marshal(e.Details)
	var actorID interface{}
	if e.ActorID != nil {
		actorID = *e.ActorID
	}
	const q = `
		INSERT INTO audit_log (entity_type, entity_id, action, actor_id, details)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q, e.EntityType, e.EntityID, e.Action, actorID, detailsJSON).
		Scan(&e.ID, &e.CreatedAt)
}

func (r *AuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	const q = `
		SELECT id, entity_type, entity_id, action, actor_id, details, created_at
		FROM audit_log WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.AuditEntry
	for rows.Next() {
		var e domain.AuditEntry
		var detailsJSON []byte
		if err := rows.Scan(&e.ID, &e.EntityType, &e.EntityID, &e.Action, &e.ActorID, &detailsJSON, &e.CreatedAt); err != nil {
			return nil, err
		}
		if len(detailsJSON) > 0 {
			_ = json.Unmarshal(detailsJSON, &e.Details)
		}
		list = append(list, e)
	}
	return list, rows.Err()
}
