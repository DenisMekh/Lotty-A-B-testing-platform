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
	"github.com/lotty-org/lotty/internal/repository"
	"github.com/lotty-org/lotty/internal/usecase"
)

type mockGuardrailExpRepo struct {
	experiments map[string]*domain.Experiment
}

func (m *mockGuardrailExpRepo) Create(ctx context.Context, e *domain.Experiment) error { return nil }
func (m *mockGuardrailExpRepo) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	if m.experiments != nil {
		if exp, ok := m.experiments[id]; ok {
			return exp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockGuardrailExpRepo) List(ctx context.Context) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockGuardrailExpRepo) Update(ctx context.Context, e *domain.Experiment) error {
	return nil
}

func (m *mockGuardrailExpRepo) SaveVersion(ctx context.Context, expID string, v int, s interface{}, by string) error {
	return nil
}

func (m *mockGuardrailExpRepo) GetRunningByFlagKeys(ctx context.Context, keys []string) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockGuardrailExpRepo) SetGuardrailRollback(ctx context.Context, expID string, rb bool) error {
	return nil
}

func (m *mockGuardrailExpRepo) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeID string) (bool, error) {
	return false, nil
}

type mockGuardrailRepo struct {
	rules     []domain.GuardrailRule
	createErr error
	triggers  []domain.GuardrailTrigger
}

func (m *mockGuardrailRepo) GetByID(ctx context.Context, id string) (*domain.GuardrailRule, error) {
	for i := range m.rules {
		if m.rules[i].ID == id {
			return &m.rules[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockGuardrailRepo) ListByExperiment(ctx context.Context, expID string) ([]domain.GuardrailRule, error) {
	var out []domain.GuardrailRule
	for _, r := range m.rules {
		if r.ExperimentID == expID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *mockGuardrailRepo) ListRulesForRunningExperiments(ctx context.Context) ([]domain.GuardrailRule, error) {
	return m.rules, nil
}

func (m *mockGuardrailRepo) Create(ctx context.Context, gr *domain.GuardrailRule) error {
	if m.createErr != nil {
		return m.createErr
	}
	gr.ID = "g1"
	gr.CreatedAt = time.Now()
	m.rules = append(m.rules, *gr)
	return nil
}

func (m *mockGuardrailRepo) CreateTrigger(ctx context.Context, t *domain.GuardrailTrigger) error {
	t.ID = "trigger-1"
	t.TriggeredAt = time.Now()
	m.triggers = append(m.triggers, *t)
	return nil
}

func (m *mockGuardrailRepo) ListTriggersByExperiment(ctx context.Context, expID string) ([]domain.GuardrailTrigger, error) {
	var out []domain.GuardrailTrigger
	for _, t := range m.triggers {
		if t.ExperimentID == expID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *mockGuardrailRepo) Update(ctx context.Context, gr *domain.GuardrailRule) error {
	for i := range m.rules {
		if m.rules[i].ID == gr.ID {
			m.rules[i] = *gr
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockGuardrailRepo) Delete(ctx context.Context, id string) error {
	for i := range m.rules {
		if m.rules[i].ID == id {
			m.rules = append(m.rules[:i], m.rules[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

type mockGuardrailEventRepo struct{}

func (m *mockGuardrailEventRepo) Save(ctx context.Context, e *domain.Event) error { return nil }
func (m *mockGuardrailEventRepo) Exists(ctx context.Context, id string) (bool, error) {
	return false, nil
}

func (m *mockGuardrailEventRepo) HasExposureForDecision(ctx context.Context, did string) (bool, error) {
	return false, nil
}
func (m *mockGuardrailEventRepo) MarkAttributed(ctx context.Context, did string) error { return nil }
func (m *mockGuardrailEventRepo) MarkRejected(ctx context.Context, did string) error   { return nil }
func (m *mockGuardrailEventRepo) GetPendingByDecision(ctx context.Context, did string) ([]domain.Event, error) {
	return nil, nil
}

func (m *mockGuardrailEventRepo) DecisionExists(ctx context.Context, did string) (bool, error) {
	return false, nil
}

func (m *mockGuardrailEventRepo) CountAttributedByExperimentAndType(ctx context.Context, expID, etype string, since time.Time) (int, error) {
	return 0, nil
}

func (m *mockGuardrailEventRepo) GetAttributedLatencyValuesByExperiment(ctx context.Context, expID string, since time.Time) ([]float64, error) {
	return nil, nil
}

type mockGuardrailAuditRepo struct{}

func (m *mockGuardrailAuditRepo) Create(ctx context.Context, e *domain.AuditEntry) error {
	return nil
}

func (m *mockGuardrailAuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	return nil, nil
}

type mockGuardrailMetricRepo struct {
	metrics map[string]*domain.Metric
}

func (m *mockGuardrailMetricRepo) List(ctx context.Context) ([]domain.Metric, error) { return nil, nil }
func (m *mockGuardrailMetricRepo) GetByName(ctx context.Context, name string) (*domain.Metric, error) {
	if m.metrics != nil {
		return m.metrics[name], nil
	}
	return nil, nil
}

func (m *mockGuardrailMetricRepo) Create(ctx context.Context, metric *domain.Metric) error {
	return nil
}

func (m *mockGuardrailMetricRepo) Update(ctx context.Context, metric *domain.Metric) error {
	return nil
}

var _ repository.ExperimentRepository = (*mockGuardrailExpRepo)(nil)

func TestAddGuardrail_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{
		"exp-1": {ID: "exp-1", Status: domain.StatusDraft},
	}}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{}}
	metricRepo := &mockGuardrailMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}}}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, metricRepo)
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.POST("/experiments/:id/guardrails", h.AddGuardrail)

	body := `{"metric_key":"error_rate","threshold":0.1,"window_minutes":5,"action":"pause"}`
	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/guardrails", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var resp domain.GuardrailRule
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "error_rate", resp.MetricKey)
	assert.Equal(t, "pause", string(resp.Action))
}

func TestAddGuardrail_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	uc := usecase.NewGuardrailUseCase(&mockGuardrailRepo{}, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, &mockGuardrailMetricRepo{})
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.POST("/experiments/:id/guardrails", h.AddGuardrail)

	req := httptest.NewRequest(http.MethodPost, "/experiments/exp-1/guardrails", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListGuardrails_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1"}}}
	guardrailRepo := &mockGuardrailRepo{
		rules: []domain.GuardrailRule{
			{ID: "g1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause},
		},
	}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, &mockGuardrailMetricRepo{})
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.GET("/experiments/:id/guardrails", h.ListGuardrails)

	req := httptest.NewRequest(http.MethodGet, "/experiments/exp-1/guardrails", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var list []domain.GuardrailRule
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.Len(t, list, 1)
	assert.Equal(t, "g1", list[0].ID)
}

func TestUpdateGuardrail_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	guardrailRepo := &mockGuardrailRepo{
		rules: []domain.GuardrailRule{
			{ID: "g1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause},
		},
	}
	metricRepo := &mockGuardrailMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}, "latency_avg": {Name: "latency_avg"}}}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, metricRepo)
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.PUT("/experiments/:id/guardrails/:gid", h.UpdateGuardrail)

	body := `{"metric_key":"latency_avg","threshold":0.5,"window_minutes":10,"action":"rollback"}`
	req := httptest.NewRequest(http.MethodPut, "/experiments/exp-1/guardrails/g1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp domain.GuardrailRule
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "latency_avg", resp.MetricKey)
}

func TestUpdateGuardrail_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{}}
	metricRepo := &mockGuardrailMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}}}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, metricRepo)
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.PUT("/experiments/:id/guardrails/:gid", h.UpdateGuardrail)

	body := `{"metric_key":"error_rate","threshold":0.1,"window_minutes":5,"action":"pause"}`
	req := httptest.NewRequest(http.MethodPut, "/experiments/exp-1/guardrails/nonexistent", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteGuardrail_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	guardrailRepo := &mockGuardrailRepo{
		rules: []domain.GuardrailRule{
			{ID: "g1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause},
		},
	}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, &mockGuardrailMetricRepo{})
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.DELETE("/experiments/:id/guardrails/:gid", h.DeleteGuardrail)

	req := httptest.NewRequest(http.MethodDelete, "/experiments/exp-1/guardrails/g1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteGuardrail_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{}}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, &mockGuardrailMetricRepo{})
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.DELETE("/experiments/:id/guardrails/:gid", h.DeleteGuardrail)

	req := httptest.NewRequest(http.MethodDelete, "/experiments/exp-1/guardrails/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListTriggers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expRepo := &mockGuardrailExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1"}}}
	guardrailRepo := &mockGuardrailRepo{
		triggers: []domain.GuardrailTrigger{
			{ID: "t1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.1, ActualValue: 0.15, ActionTaken: domain.GuardrailActionPause},
		},
	}
	uc := usecase.NewGuardrailUseCase(guardrailRepo, &mockGuardrailEventRepo{}, expRepo, &mockGuardrailAuditRepo{}, &mockGuardrailMetricRepo{})
	h := NewGuardrailHandler(uc)
	r := gin.New()
	r.GET("/experiments/:id/guardrail-triggers", h.ListTriggers)

	req := httptest.NewRequest(http.MethodGet, "/experiments/exp-1/guardrail-triggers", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var list []domain.GuardrailTrigger
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.Len(t, list, 1)
}
