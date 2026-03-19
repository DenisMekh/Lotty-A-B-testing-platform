package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestProcessEventBatch_CountsDuplicate_WhenSameEventIDTwice(t *testing.T) {
	et := &domain.EventType{Name: "exposure", IsExposure: true}
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{"exposure": et}}
	eventRepo := &mockEventRepo{decisionExists: map[string]bool{"dec-1": true}}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-1", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
			{ID: "ev-1", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
	assert.Equal(t, 1, result.Duplicates)
}

func TestProcessEventBatch_Rejects_WhenInvalidEventType(t *testing.T) {
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{}}
	eventRepo := &mockEventRepo{decisionExists: map[string]bool{"dec-1": true}}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-1", EventType: "unknown_type", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Invalid, 1)
	assert.Contains(t, result.Invalid[0].Error, "не найден")
}

func TestProcessEventBatch_Rejects_WhenRequiredPropertyMissing(t *testing.T) {
	et := &domain.EventType{Name: "signup", RequiredFields: []string{"email"}}
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{"signup": et}}
	eventRepo := &mockEventRepo{decisionExists: map[string]bool{"dec-1": true}}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-1", EventType: "signup", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Invalid, 1)
	assert.Contains(t, result.Invalid[0].Error, "email")
}

func TestProcessEventBatch_Rejects_WhenDecisionNotFound(t *testing.T) {
	et := &domain.EventType{Name: "exposure", IsExposure: true}
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{"exposure": et}}
	eventRepo := &mockEventRepo{decisionExists: map[string]bool{}}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-1", EventType: "exposure", DecisionID: "unknown-dec", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	assert.Equal(t, 1, result.Rejected)
	assert.Contains(t, result.Invalid[0].Error, "decision_id")
}

func TestProcessEventBatch_AttributesConversion_WhenExposureExists(t *testing.T) {
	etExposure := &domain.EventType{Name: "exposure", IsExposure: true}
	etConversion := &domain.EventType{Name: "conversion", RequiresExposure: true}
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{
		"exposure":   etExposure,
		"conversion": etConversion,
	}}
	eventRepo := &mockEventRepo{
		decisionExists: map[string]bool{"dec-1": true},
		hasExposure:    map[string]bool{"dec-1": true},
	}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-conv-1", EventType: "conversion", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestProcessEventBatch_Rejects_WhenValidationFails(t *testing.T) {
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{}}
	eventRepo := &mockEventRepo{}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	// Пустой ID — провалит валидацию
	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	assert.Equal(t, 1, result.Rejected)
}

func TestProcessEventBatch_ProcessesExposure_SetsAttributed(t *testing.T) {
	et := &domain.EventType{Name: "exposure", IsExposure: true}
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{"exposure": et}}
	eventRepo := &mockEventRepo{decisionExists: map[string]bool{"dec-1": true}}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	ctx := context.Background()

	req := domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "ev-1", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	}
	result, err := uc.ProcessEventBatch(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
	assert.Equal(t, 0, result.Rejected)
}

func TestProcessEventBatch_EmptyBatch(t *testing.T) {
	eventTypeRepo := &mockEventTypeRepo{types: map[string]*domain.EventType{}}
	eventRepo := &mockEventRepo{}

	uc := NewEventUsecase(eventTypeRepo, eventRepo)
	result, err := uc.ProcessEventBatch(context.Background(), domain.EventBatchRequest{Events: []domain.IncomingEvent{}})
	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	assert.Equal(t, 0, result.Rejected)
}
