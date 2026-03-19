package domain

import "time"

type ReviewDecision string

const (
	ReviewApproved         ReviewDecision = "approved"
	ReviewRejected         ReviewDecision = "rejected"
	ReviewChangesRequested ReviewDecision = "changes_requested"
)

func ValidReviewDecision(d ReviewDecision) bool {
	return d == ReviewApproved || d == ReviewRejected || d == ReviewChangesRequested
}

type Review struct {
	ID           string         `json:"id"`
	ExperimentID string         `json:"experiment_id"`
	ReviewerID   string         `json:"reviewer_id"`
	Decision     ReviewDecision `json:"decision"`
	Comment      string         `json:"comment,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}
