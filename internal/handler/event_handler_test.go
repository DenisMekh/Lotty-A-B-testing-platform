package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/usecase"
)

// --- моки для EventHandler ---

type mockEventTypeRepoH struct {
	types map[string]*domain.EventType
}

func (m *mockEventTypeRepoH) Create(_ context.Context, _ *domain.EventType) error { return nil }
func (m *mockEventTypeRepoH) GetByName(_ context.Context, name string) (*domain.EventType, error) {
	return m.types[name], nil
}
func (m *mockEventTypeRepoH) List(_ context.Context) ([]domain.EventType, error) { return nil, nil }

type mockEventRepoH struct {
	decisionExists map[string]bool
	hasExposure    map[string]bool
	savedIDs       map[string]bool
}

func (m *mockEventRepoH) Save(_ context.Context, e *domain.Event) error {
	if m.savedIDs != nil && m.savedIDs[e.ID] {
		return domain.ErrDuplicateEvent
	}
	if m.savedIDs == nil {
		m.savedIDs = make(map[string]bool)
	}
	m.savedIDs[e.ID] = true
	return nil
}
func (m *mockEventRepoH) Exists(_ context.Context, _ string) (bool, error) { return false, nil }
func (m *mockEventRepoH) HasExposureForDecision(_ context.Context, did string) (bool, error) {
	return m.hasExposure[did], nil
}
func (m *mockEventRepoH) MarkAttributed(_ context.Context, _ string) error { return nil }
func (m *mockEventRepoH) MarkRejected(_ context.Context, _ string) error   { return nil }
func (m *mockEventRepoH) GetPendingByDecision(_ context.Context, _ string) ([]domain.Event, error) {
	return nil, nil
}

func (m *mockEventRepoH) DecisionExists(_ context.Context, did string) (bool, error) {
	return m.decisionExists[did], nil
}

func (m *mockEventRepoH) CountAttributedByExperimentAndType(_ context.Context, _, _ string, _ time.Time) (int, error) {
	return 0, nil
}

func (m *mockEventRepoH) GetAttributedLatencyValuesByExperiment(_ context.Context, _ string, _ time.Time) ([]float64, error) {
	return nil, nil
}

func TestEventHandler_ProcessBatch_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	etRepo := &mockEventTypeRepoH{types: map[string]*domain.EventType{
		"exposure": {Name: "exposure", IsExposure: true},
	}}
	evRepo := &mockEventRepoH{decisionExists: map[string]bool{"dec-1": true}}
	uc := usecase.NewEventUsecase(etRepo, evRepo)
	h := NewEventHandler(uc)

	r := gin.New()
	r.POST("/events/batch", h.ProcessBatch)

	body, _ := json.Marshal(domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "e1", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/events/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var result domain.EventBatchResult
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
	assert.Equal(t, 0, result.Rejected)
}

func TestEventHandler_ProcessBatch_InvalidEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	etRepo := &mockEventTypeRepoH{types: map[string]*domain.EventType{}}
	evRepo := &mockEventRepoH{decisionExists: map[string]bool{"dec-1": true}}
	uc := usecase.NewEventUsecase(etRepo, evRepo)
	h := NewEventHandler(uc)

	r := gin.New()
	r.POST("/events/batch", h.ProcessBatch)

	body, _ := json.Marshal(domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "e1", EventType: "unknown", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: time.Now()},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/events/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var result domain.EventBatchResult
	_ = json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, 0, result.Processed)
	assert.Equal(t, 1, result.Rejected)
}

func TestEventHandler_ProcessBatch_Deduplication(t *testing.T) {
	gin.SetMode(gin.TestMode)

	etRepo := &mockEventTypeRepoH{types: map[string]*domain.EventType{
		"exposure": {Name: "exposure", IsExposure: true},
	}}
	evRepo := &mockEventRepoH{decisionExists: map[string]bool{"dec-1": true}}
	uc := usecase.NewEventUsecase(etRepo, evRepo)
	h := NewEventHandler(uc)

	r := gin.New()
	r.POST("/events/batch", h.ProcessBatch)

	ts := time.Now()
	body, _ := json.Marshal(domain.EventBatchRequest{
		Events: []domain.IncomingEvent{
			{ID: "same-id", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: ts},
			{ID: "same-id", EventType: "exposure", DecisionID: "dec-1", SubjectID: "sub1", Properties: map[string]interface{}{}, EventTimestamp: ts},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/events/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var result domain.EventBatchResult
	_ = json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, 1, result.Processed)
	assert.Equal(t, 1, result.Duplicates)
}

func TestEventHandler_ProcessBatch_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	etRepo := &mockEventTypeRepoH{types: map[string]*domain.EventType{}}
	evRepo := &mockEventRepoH{}
	uc := usecase.NewEventUsecase(etRepo, evRepo)
	h := NewEventHandler(uc)

	r := gin.New()
	r.POST("/events/batch", h.ProcessBatch)

	req := httptest.NewRequest(http.MethodPost, "/events/batch", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
