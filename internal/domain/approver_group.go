package domain

import "time"

type ApproverGroup struct {
	ID             string    `json:"id"`
	ExperimenterID string    `json:"experimenter_id"`
	MinApprovals   int       `json:"min_approvals"`
	ApproverIDs    []string  `json:"approver_ids"`
	CreatedAt      time.Time `json:"created_at"`
}
