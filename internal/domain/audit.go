package domain

import "time"

type ConflictAuditEntry struct {
	ID                 string                 `json:"id"`
	DecisionID         string                 `json:"decision_id"`
	SubjectID          string                 `json:"subject_id"`
	Domain             string                 `json:"domain"`
	WinnerExperimentID string                 `json:"winner_experiment_id"`
	LoserExperimentIDs []string               `json:"loser_experiment_ids"`
	Policy             string                 `json:"policy"`
	Reason             string                 `json:"reason"`
	Payload            map[string]interface{} `json:"payload,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
}

type AuditEntry struct {
	ID         string                 `json:"id"`
	EntityType string                 `json:"entity_type"`
	EntityID   string                 `json:"entity_id"`
	Action     string                 `json:"action"`
	ActorID    *string                `json:"actor_id,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
}
