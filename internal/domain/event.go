package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

type EventType struct {
	ID               string                     `json:"id"`
	Name             string                     `json:"name"`
	DisplayName      string                     `json:"display_name,omitempty"`
	Description      string                     `json:"description,omitempty"`
	RequiredFields   []string                   `json:"required_fields"`
	FieldValidations map[string]FieldValidation `json:"field_validations"`
	RequiresExposure bool                       `json:"requires_exposure"`
	IsExposure       bool                       `json:"is_exposure"`
	Archived         bool                       `json:"archived"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
}

type FieldValidation struct {
	Type string `json:"type"`
}

func (et *EventType) ValidateEventProperties(props map[string]interface{}) error {
	for _, name := range et.RequiredFields {
		if _, ok := props[name]; !ok {
			return fmt.Errorf("обязательное поле %q отсутствует", name)
		}
	}
	for name, v := range et.FieldValidations {
		val, ok := props[name]
		if !ok {
			continue
		}
		if err := validateFieldType(val, v.Type); err != nil {
			return fmt.Errorf("поле %q: %w", name, err)
		}
	}
	return nil
}

func validateFieldType(val interface{}, typ string) error {
	switch typ {
	case "string":
		if _, ok := val.(string); !ok {
			return fmt.Errorf("ожидается string")
		}
	case "number":
		switch val.(type) {
		case float64, int, int64, json.Number:
			return nil
		}
		return fmt.Errorf("ожидается number")
	case "boolean":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("ожидается boolean")
		}
	case "object":
		if _, ok := val.(map[string]interface{}); !ok {
			return fmt.Errorf("ожидается object")
		}
	case "array":
		if _, ok := val.([]interface{}); !ok {
			return fmt.Errorf("ожидается array")
		}
	default:
		return fmt.Errorf("неизвестный тип %q", typ)
	}
	return nil
}

type AttributionStatus string

const (
	AttributionPending    AttributionStatus = "pending"
	AttributionAttributed AttributionStatus = "attributed"
	AttributionRejected   AttributionStatus = "rejected"
)

type Event struct {
	ID                string                 `json:"id"`
	EventType         string                 `json:"event_type"`
	DecisionID        string                 `json:"decision_id"`
	SubjectID         string                 `json:"subject_id"`
	Properties        map[string]interface{} `json:"properties"`
	EventTimestamp    time.Time              `json:"event_timestamp"`
	ReceivedAt        time.Time              `json:"received_at"`
	AttributionStatus AttributionStatus      `json:"attribution_status"`
	CreatedAt         time.Time              `json:"created_at"`
}

type IncomingEvent struct {
	ID             string                 `json:"id"`
	EventType      string                 `json:"event_type"`
	DecisionID     string                 `json:"decision_id"`
	SubjectID      string                 `json:"subject_id"`
	Properties     map[string]interface{} `json:"properties"`
	EventTimestamp time.Time              `json:"event_timestamp"`
}

func (e *IncomingEvent) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("id обязателен")
	}
	if e.EventType == "" {
		return fmt.Errorf("event_type обязателен")
	}
	if e.DecisionID == "" {
		return fmt.Errorf("decision_id обязателен")
	}
	if e.SubjectID == "" {
		return fmt.Errorf("subject_id обязателен")
	}
	if e.EventTimestamp.IsZero() {
		return fmt.Errorf("event_timestamp обязателен")
	}
	if e.Properties == nil {
		e.Properties = make(map[string]interface{})
	}
	return nil
}

type EventBatchRequest struct {
	Events []IncomingEvent `json:"events"`
}

type EventBatchResult struct {
	Processed  int                  `json:"processed"`
	Duplicates int                  `json:"duplicates"`
	Rejected   int                  `json:"rejected"`
	Invalid    []InvalidEventResult `json:"invalid,omitempty"`
}

type InvalidEventResult struct {
	EventID string `json:"event_id"`
	Error   string `json:"error"`
}
