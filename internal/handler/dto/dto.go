package dto

import (
	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/usecase"
)

// User

type CreateUserRequest struct {
	Username string      `json:"username" binding:"required"`
	Role     domain.Role `json:"role" binding:"required"`
}

type UpdateRoleRequest struct {
	Role domain.Role `json:"role" binding:"required"`
}

// Flag

type CreateFlagRequest struct {
	Key          string           `json:"key" binding:"required"`
	ValueType    domain.ValueType `json:"value_type" binding:"required"`
	DefaultValue interface{}      `json:"default_value" binding:"required"`
	Description  string           `json:"description"`
}

type UpdateDefaultRequest struct {
	DefaultValue interface{} `json:"default_value" binding:"required"`
}

type UpdateFlagRequest struct {
	Description  *string     `json:"description"`
	ValueType    *string     `json:"value_type"`
	DefaultValue interface{} `json:"default_value"`
}

// Experiment

type CreateExperimentRequest struct {
	Name               string                  `json:"name" binding:"required"`
	FlagKey            string                  `json:"flag_key" binding:"required"`
	Status             domain.ExperimentStatus `json:"status"`
	OwnerID            string                  `json:"owner_id" binding:"required"`
	AudiencePercentage float64                 `json:"audience_percentage" binding:"required"`
	TargetingRules     *domain.TargetingRule   `json:"targeting_rules"`
	Description        string                  `json:"description"`
	Hypothesis         string                  `json:"hypothesis"`
	Variants           []domain.Variant        `json:"variants" binding:"required"`
	MetricIDs          []string                `json:"metric_ids"`
	ConflictDomains    []string                `json:"conflict_domains"`
	ConflictPolicy     domain.ConflictPolicy   `json:"conflict_policy"`
	Priority           int                     `json:"priority"`
	Bid                float64                 `json:"bid"`
}

type UpdateExperimentRequest struct {
	Name               string                `json:"name"`
	AudiencePercentage float64               `json:"audience_percentage"`
	TargetingRules     *domain.TargetingRule `json:"targeting_rules"`
	Description        string                `json:"description"`
	Hypothesis         string                `json:"hypothesis"`
	Variants           []domain.Variant      `json:"variants"`
	MetricIDs          []string              `json:"metric_ids"`
	ConflictDomains    []string              `json:"conflict_domains"`
	ConflictPolicy     domain.ConflictPolicy `json:"conflict_policy"`
	Priority           int                   `json:"priority"`
	Bid                float64               `json:"bid"`
}

type ReviewRequest struct {
	Decision domain.ReviewDecision `json:"decision" binding:"required"`
	Comment  string                `json:"comment"`
}

type CompleteRequest struct {
	ConclusionType  domain.ConclusionType `json:"conclusion_type" binding:"required"`
	Comment         string                `json:"comment" binding:"required"`
	WinnerVariantID *string               `json:"winner_variant_id"`
}

// Decide

type DecideRequest struct {
	SubjectID  string                 `json:"subject_id" binding:"required"`
	Attributes map[string]interface{} `json:"attributes"`
	FlagKeys   []string               `json:"flag_keys" binding:"required"`
}

type DecideResponse struct {
	Decisions         []usecase.Decision         `json:"decisions"`
	ConflictsResolved []usecase.ConflictResolved `json:"conflicts_resolved,omitempty"`
}

// EventType

type CreateEventTypeRequest struct {
	Name             string                            `json:"name" binding:"required"`
	DisplayName      string                            `json:"display_name"`
	Description      string                            `json:"description"`
	RequiredFields   []string                          `json:"required_fields"`
	FieldValidations map[string]domain.FieldValidation `json:"field_validations"`
	RequiresExposure bool                              `json:"requires_exposure"`
	IsExposure       bool                              `json:"is_exposure"`
}

// Guardrail

type AddGuardrailRequest struct {
	MetricKey     string                 `json:"metric_key" binding:"required"`
	Threshold     float64                `json:"threshold" binding:"required"`
	WindowMinutes int                    `json:"window_minutes" binding:"required"`
	Action        domain.GuardrailAction `json:"action" binding:"required"`
}

type UpdateGuardrailRequest struct {
	MetricKey     string                 `json:"metric_key" binding:"required"`
	Threshold     float64                `json:"threshold" binding:"required"`
	WindowMinutes int                    `json:"window_minutes" binding:"required"`
	Action        domain.GuardrailAction `json:"action" binding:"required"`
}

// ApproverGroup

type CreateApproverGroupRequest struct {
	ExperimenterID string   `json:"experimenter_id" binding:"required"`
	MinApprovals   int      `json:"min_approvals" binding:"required"`
	ApproverIDs    []string `json:"approver_ids" binding:"required"`
}

type UpdateApproverGroupRequest struct {
	MinApprovals int      `json:"min_approvals" binding:"required"`
	ApproverIDs  []string `json:"approver_ids" binding:"required"`
}

// Metric

type CreateMetricRequest struct {
	Name            string  `json:"name" binding:"required"`
	DisplayName     string  `json:"display_name"`
	Description     string  `json:"description"`
	AggregationType string  `json:"aggregation_type" binding:"required"`
	EventType       string  `json:"event_type"`
	PropertyKey     *string `json:"property_key"`
}

// Learning

type CreateLearningRequest struct {
	ExperimentID     string                `json:"experiment_id" binding:"required"`
	Hypothesis       string                `json:"hypothesis" binding:"required"`
	PrimaryMetric    string                `json:"primary_metric" binding:"required"`
	GuardrailsUsed   []string              `json:"guardrails_used"`
	Result           domain.LearningResult `json:"result" binding:"required"`
	ResultComment    string                `json:"result_comment" binding:"required"`
	WinnerVariant    string                `json:"winner_variant"`
	TargetingSummary string                `json:"targeting_summary"`
	Tags             []string              `json:"tags"`
	Notes            string                `json:"notes" binding:"required"`
	ReportLink       string                `json:"report_link"`
	TicketLink       string                `json:"ticket_link"`
}

type UpdateLearningRequest struct {
	Hypothesis       string                `json:"hypothesis" binding:"required"`
	PrimaryMetric    string                `json:"primary_metric" binding:"required"`
	GuardrailsUsed   []string              `json:"guardrails_used"`
	Result           domain.LearningResult `json:"result" binding:"required"`
	ResultComment    string                `json:"result_comment" binding:"required"`
	WinnerVariant    string                `json:"winner_variant"`
	TargetingSummary string                `json:"targeting_summary"`
	Tags             []string              `json:"tags"`
	Notes            string                `json:"notes" binding:"required"`
	ReportLink       string                `json:"report_link"`
	TicketLink       string                `json:"ticket_link"`
}
