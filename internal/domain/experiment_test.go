package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExperiment_Validate(t *testing.T) {
	tests := []struct {
		name    string
		exp     Experiment
		wantErr string
	}{
		{"missing name", Experiment{FlagKey: "f", Status: StatusDraft, OwnerID: "u1", AudiencePercentage: 50}, "название"},
		{"missing flag_key", Experiment{Name: "n", Status: StatusDraft, OwnerID: "u1", AudiencePercentage: 50}, "ключ флага"},
		{"invalid status", Experiment{Name: "n", FlagKey: "f", Status: "invalid", OwnerID: "u1", AudiencePercentage: 50}, "неверный статус"},
		{"missing owner", Experiment{Name: "n", FlagKey: "f", Status: StatusDraft, AudiencePercentage: 50}, "владелец"},
		{"audience zero", Experiment{Name: "n", FlagKey: "f", Status: StatusDraft, OwnerID: "u1", AudiencePercentage: 0}, "аудитори"},
		{"audience over 100", Experiment{Name: "n", FlagKey: "f", Status: StatusDraft, OwnerID: "u1", AudiencePercentage: 101}, "аудитори"},
		{"valid", Experiment{Name: "n", FlagKey: "f", Status: StatusDraft, OwnerID: "u1", AudiencePercentage: 50}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.exp.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			}
		})
	}
}

func TestExperimentStatus_ValidTransition(t *testing.T) {
	tests := []struct {
		from ExperimentStatus
		to   ExperimentStatus
		ok   bool
	}{
		{StatusDraft, StatusInReview, true},
		{StatusDraft, StatusCompleted, false},
		{StatusInReview, StatusApproved, true},
		{StatusInReview, StatusRejected, true},
		{StatusApproved, StatusRunning, true},
		{StatusRunning, StatusPaused, true},
		{StatusRunning, StatusCompleted, true},
		{StatusPaused, StatusRunning, true},
		{StatusCompleted, StatusArchived, true},
		{StatusRejected, StatusDraft, true},
		{StatusArchived, StatusDraft, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"_to_"+string(tt.to), func(t *testing.T) {
			assert.Equal(t, tt.ok, tt.from.ValidTransition(tt.to))
		})
	}
}

func TestValidTransition_AllValid(t *testing.T) {
	validTransitions := []struct {
		from, to ExperimentStatus
	}{
		{StatusDraft, StatusInReview},
		{StatusDraft, StatusArchived},
		{StatusInReview, StatusApproved},
		{StatusInReview, StatusRejected},
		{StatusInReview, StatusDraft},
		{StatusApproved, StatusRunning},
		{StatusRunning, StatusPaused},
		{StatusRunning, StatusCompleted},
		{StatusPaused, StatusRunning},
		{StatusPaused, StatusCompleted},
		{StatusCompleted, StatusArchived},
		{StatusRejected, StatusDraft},
	}
	for _, tt := range validTransitions {
		assert.True(t, tt.from.ValidTransition(tt.to), "%s -> %s should be valid", tt.from, tt.to)
	}
}

func TestValidTransition_AllInvalid(t *testing.T) {
	invalidTransitions := []struct {
		from, to ExperimentStatus
	}{
		{StatusRunning, StatusDraft},
		{StatusRunning, StatusInReview},
		{StatusCompleted, StatusRunning},
		{StatusCompleted, StatusDraft},
		{StatusArchived, StatusDraft},
		{StatusArchived, StatusRunning},
		{StatusDraft, StatusRunning},
		{StatusDraft, StatusCompleted},
		{StatusApproved, StatusDraft},
		{StatusRejected, StatusRunning},
	}
	for _, tt := range invalidTransitions {
		assert.False(t, tt.from.ValidTransition(tt.to), "%s -> %s should be invalid", tt.from, tt.to)
	}
}

func TestValidExperimentStatus(t *testing.T) {
	assert.True(t, ValidExperimentStatus(StatusDraft))
	assert.True(t, ValidExperimentStatus(StatusRunning))
	assert.False(t, ValidExperimentStatus(ExperimentStatus("unknown")))
}
