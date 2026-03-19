package domain

import (
	"fmt"
	"time"
)

type ExperimentStatus string

const (
	StatusDraft     ExperimentStatus = "draft"
	StatusInReview  ExperimentStatus = "in_review"
	StatusApproved  ExperimentStatus = "approved"
	StatusRunning   ExperimentStatus = "running"
	StatusPaused    ExperimentStatus = "paused"
	StatusCompleted ExperimentStatus = "completed"
	StatusArchived  ExperimentStatus = "archived"
	StatusRejected  ExperimentStatus = "rejected"
)

var validStatuses = map[ExperimentStatus]struct{}{
	StatusDraft:     {},
	StatusInReview:  {},
	StatusApproved:  {},
	StatusRunning:   {},
	StatusPaused:    {},
	StatusCompleted: {},
	StatusArchived:  {},
	StatusRejected:  {},
}

func ValidExperimentStatus(s ExperimentStatus) bool {
	_, ok := validStatuses[s]
	return ok
}

var statusTransitions = map[ExperimentStatus]map[ExperimentStatus]struct{}{
	StatusDraft:     {StatusInReview: {}, StatusArchived: {}},
	StatusInReview:  {StatusApproved: {}, StatusRejected: {}, StatusDraft: {}},
	StatusApproved:  {StatusRunning: {}},
	StatusRunning:   {StatusPaused: {}, StatusCompleted: {}},
	StatusPaused:    {StatusRunning: {}, StatusCompleted: {}},
	StatusCompleted: {StatusArchived: {}},
	StatusArchived:  {},
	StatusRejected:  {StatusDraft: {}},
}

func (s ExperimentStatus) ValidTransition(to ExperimentStatus) bool {
	allowed, ok := statusTransitions[s]
	if !ok {
		return false
	}
	_, ok = allowed[to]
	return ok
}

type ConflictPolicy string

const (
	PolicyMutualExclusion ConflictPolicy = "mutual_exclusion"
	PolicyPriority        ConflictPolicy = "priority"
	PolicyBid             ConflictPolicy = "bid"
)

func ValidConflictPolicy(p ConflictPolicy) bool {
	switch p {
	case PolicyMutualExclusion, PolicyPriority, PolicyBid:
		return true
	default:
		return false
	}
}

func (p ConflictPolicy) Rank() int {
	switch p {
	case PolicyPriority:
		return 3
	case PolicyBid:
		return 2
	case PolicyMutualExclusion, "":
		return 1
	default:
		return 0
	}
}

func (p ConflictPolicy) String() string {
	if p == "" {
		return string(PolicyMutualExclusion)
	}
	return string(p)
}

type ConclusionType string

const (
	ConclusionRolloutWinner ConclusionType = "rollout_winner"
	ConclusionRollback      ConclusionType = "rollback"
	ConclusionNoEffect      ConclusionType = "no_effect"
)

type Experiment struct {
	ID                 string           `json:"id"`
	Name               string           `json:"name"`
	FlagKey            string           `json:"flag_key"`
	Status             ExperimentStatus `json:"status"`
	OwnerID            string           `json:"owner_id"`
	AudiencePercentage float64          `json:"audience_percentage"`
	TargetingRules     *TargetingRule   `json:"targeting_rules,omitempty"`
	ConfigVersion      int              `json:"config_version"`
	Description        string           `json:"description"`
	Hypothesis         string           `json:"hypothesis"`
	ConclusionType     *ConclusionType  `json:"conclusion_type,omitempty"`
	ConclusionComment  string           `json:"conclusion_comment"`
	WinnerVariantID    *string          `json:"winner_variant_id,omitempty"`
	GuardrailRollback  bool             `json:"guardrail_rollback,omitempty"`
	PausedByGuardrail  bool             `json:"paused_by_guardrail,omitempty"`
	ConflictDomains    []string         `json:"conflict_domains,omitempty"`
	ConflictPolicy     ConflictPolicy   `json:"conflict_policy,omitempty"`
	Priority           int              `json:"priority,omitempty"`
	Bid                float64          `json:"bid,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
	StartedAt          *time.Time       `json:"started_at,omitempty"`
	CompletedAt        *time.Time       `json:"completed_at,omitempty"`
	Variants           []Variant        `json:"variants,omitempty"`
	MetricIDs          []string         `json:"metric_ids,omitempty"`
}

type Variant struct {
	ID           string      `json:"id"`
	ExperimentID string      `json:"experiment_id"`
	Key          string      `json:"key"`
	Value        interface{} `json:"value"`
	Weight       float64     `json:"weight"`
	IsControl    bool        `json:"is_control"`
	CreatedAt    time.Time   `json:"created_at"`
}

type ExperimentVersion struct {
	ID             string      `json:"id"`
	ExperimentID   string      `json:"experiment_id"`
	Version        int         `json:"version"`
	ConfigSnapshot interface{} `json:"config_snapshot"`
	ChangedBy      *string     `json:"changed_by,omitempty"`
	ChangedAt      time.Time   `json:"changed_at"`
}

func (e *Experiment) Validate() error {
	if e.Name == "" {
		return fmt.Errorf("название обязательно")
	}
	if e.FlagKey == "" {
		return fmt.Errorf("ключ флага обязателен")
	}
	if !ValidExperimentStatus(e.Status) {
		return fmt.Errorf("неверный статус: %s", e.Status)
	}
	if e.OwnerID == "" {
		return fmt.Errorf("владелец обязателен")
	}
	if e.AudiencePercentage <= 0 || e.AudiencePercentage > 100 {
		return fmt.Errorf("доля аудитории должна быть от 0 до 100")
	}
	return nil
}
