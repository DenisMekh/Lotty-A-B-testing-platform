package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIncomingEvent_Validate(t *testing.T) {
	validTs := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		event   IncomingEvent
		wantErr string
	}{
		{"valid", IncomingEvent{ID: "e1", EventType: "exposure", DecisionID: "d1", SubjectID: "s1", EventTimestamp: validTs}, ""},
		{"missing id", IncomingEvent{EventType: "exposure", DecisionID: "d1", SubjectID: "s1", EventTimestamp: validTs}, "id"},
		{"missing event_type", IncomingEvent{ID: "e1", DecisionID: "d1", SubjectID: "s1", EventTimestamp: validTs}, "event_type"},
		{"missing decision_id", IncomingEvent{ID: "e1", EventType: "exposure", SubjectID: "s1", EventTimestamp: validTs}, "decision_id"},
		{"missing subject_id", IncomingEvent{ID: "e1", EventType: "exposure", DecisionID: "d1", EventTimestamp: validTs}, "subject_id"},
		{"zero event_timestamp", IncomingEvent{ID: "e1", EventType: "exposure", DecisionID: "d1", SubjectID: "s1"}, "event_timestamp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			}
		})
	}
}

func TestValidate_AllFieldsMissing(t *testing.T) {
	e := IncomingEvent{}
	err := e.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "id")
}

func TestValidate_ZeroTimestamp(t *testing.T) {
	e := IncomingEvent{ID: "e1", EventType: "exposure", DecisionID: "d1", SubjectID: "s1"}
	err := e.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "event_timestamp")
}

func TestValidate_ValidEvent(t *testing.T) {
	e := IncomingEvent{
		ID:             "e1",
		EventType:      "exposure",
		DecisionID:     "d1",
		SubjectID:      "s1",
		EventTimestamp: time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC),
	}
	err := e.Validate()
	assert.NoError(t, err)
}

func TestIncomingEvent_Validate_InitializesNilProperties(t *testing.T) {
	e := &IncomingEvent{ID: "e1", EventType: "exposure", DecisionID: "d1", SubjectID: "s1", EventTimestamp: time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)}
	assert.Nil(t, e.Properties)
	err := e.Validate()
	assert.NoError(t, err)
	assert.NotNil(t, e.Properties)
}

func TestEventType_ValidateEventProperties(t *testing.T) {
	tests := []struct {
		name    string
		et      EventType
		props   map[string]interface{}
		wantErr string
	}{
		{
			"valid with required fields",
			EventType{Name: "signup", RequiredFields: []string{"email"}},
			map[string]interface{}{"email": "test@test.com"},
			"",
		},
		{
			"missing required field",
			EventType{Name: "signup", RequiredFields: []string{"email"}},
			map[string]interface{}{},
			"email",
		},
		{
			"valid field type",
			EventType{Name: "purchase", FieldValidations: map[string]FieldValidation{"amount": {Type: "number"}}},
			map[string]interface{}{"amount": float64(10.5)},
			"",
		},
		{
			"invalid field type",
			EventType{Name: "purchase", FieldValidations: map[string]FieldValidation{"amount": {Type: "number"}}},
			map[string]interface{}{"amount": "not_a_number"},
			"amount",
		},
		{
			"string validation",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"name": {Type: "string"}}},
			map[string]interface{}{"name": float64(1)},
			"name",
		},
		{
			"boolean validation",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"active": {Type: "boolean"}}},
			map[string]interface{}{"active": "yes"},
			"active",
		},
		{
			"object validation pass",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"data": {Type: "object"}}},
			map[string]interface{}{"data": map[string]interface{}{"a": 1}},
			"",
		},
		{
			"object validation fail",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"data": {Type: "object"}}},
			map[string]interface{}{"data": "string"},
			"data",
		},
		{
			"array validation pass",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"items": {Type: "array"}}},
			map[string]interface{}{"items": []interface{}{1, 2, 3}},
			"",
		},
		{
			"array validation fail",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"items": {Type: "array"}}},
			map[string]interface{}{"items": "not_array"},
			"items",
		},
		{
			"unknown type",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"f": {Type: "unknown"}}},
			map[string]interface{}{"f": "val"},
			"unknown",
		},
		{
			"skip missing optional field",
			EventType{Name: "x", FieldValidations: map[string]FieldValidation{"optional": {Type: "string"}}},
			map[string]interface{}{},
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.et.ValidateEventProperties(tt.props)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			}
		})
	}
}
