package domain

import "time"

type GuardrailAction string

const (
	GuardrailActionPause    GuardrailAction = "pause"
	GuardrailActionRollback GuardrailAction = "rollback"
)

type GuardrailRule struct {
	ID            string          `json:"id"`
	ExperimentID  string          `json:"experiment_id"`
	MetricKey     string          `json:"metric_key"`
	Threshold     float64         `json:"threshold"`
	WindowMinutes int             `json:"window_minutes"`
	Action        GuardrailAction `json:"action"`
	CreatedAt     time.Time       `json:"created_at"`
}

type GuardrailTrigger struct {
	ID              string          `json:"id"`
	GuardrailRuleID string          `json:"guardrail_rule_id"`
	ExperimentID    string          `json:"experiment_id"`
	MetricKey       string          `json:"metric_key"`
	Threshold       float64         `json:"threshold"`
	ActualValue     float64         `json:"actual_value"`
	WindowMinutes   int             `json:"window_minutes"`
	ActionTaken     GuardrailAction `json:"action_taken"`
	TriggeredAt     time.Time       `json:"triggered_at"`
}

type Metric struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	DisplayName     string  `json:"display_name,omitempty"`
	Description     string  `json:"description,omitempty"`
	AggregationType string  `json:"aggregation_type"`
	EventType       string  `json:"event_type,omitempty"`
	PropertyKey     *string `json:"property_key,omitempty"`
}
