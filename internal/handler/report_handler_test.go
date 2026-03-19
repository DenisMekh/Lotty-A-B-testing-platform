package handler

import (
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

type mockReportReportRepo struct{}

func (m *mockReportReportRepo) CountUniqueSubjectsByVariant(_ context.Context, _, _ string, _, _ time.Time) (int, error) {
	return 0, nil
}

func (m *mockReportReportRepo) CountAttributedEventsByVariant(_ context.Context, _, _, _ string, _, _ time.Time) (int, error) {
	return 0, nil
}

func (m *mockReportReportRepo) GetAttributedLatencyValuesByVariant(_ context.Context, _, _ string, _, _ time.Time) ([]float64, error) {
	return nil, nil
}

type mockReportExpRepo struct {
	experiment *domain.Experiment
}

func (m *mockReportExpRepo) Create(_ context.Context, _ *domain.Experiment) error { return nil }
func (m *mockReportExpRepo) GetByID(_ context.Context, id string) (*domain.Experiment, error) {
	if m.experiment != nil && m.experiment.ID == id {
		return m.experiment, nil
	}
	return nil, domain.ErrNotFound
}
func (m *mockReportExpRepo) List(_ context.Context) ([]domain.Experiment, error)  { return nil, nil }
func (m *mockReportExpRepo) Update(_ context.Context, _ *domain.Experiment) error { return nil }
func (m *mockReportExpRepo) SaveVersion(_ context.Context, _ string, _ int, _ interface{}, _ string) error {
	return nil
}

func (m *mockReportExpRepo) GetRunningByFlagKeys(_ context.Context, _ []string) ([]domain.Experiment, error) {
	return nil, nil
}

func (m *mockReportExpRepo) SetGuardrailRollback(_ context.Context, _ string, _ bool) error {
	return nil
}

func (m *mockReportExpRepo) HasRunningOrPausedOnFlag(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

type mockReportMetricRepo struct {
	metrics []domain.Metric
}

func (m *mockReportMetricRepo) List(_ context.Context) ([]domain.Metric, error) {
	return m.metrics, nil
}

func (m *mockReportMetricRepo) GetByName(_ context.Context, _ string) (*domain.Metric, error) {
	return nil, nil
}
func (m *mockReportMetricRepo) Create(_ context.Context, _ *domain.Metric) error { return nil }
func (m *mockReportMetricRepo) Update(_ context.Context, _ *domain.Metric) error { return nil }

func TestReportHandler_GetMetricCatalog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	metricRepo := &mockReportMetricRepo{metrics: []domain.Metric{
		{ID: "m1", Name: "conversion_rate", DisplayName: "Доля конверсий"},
	}}
	uc := usecase.NewReportUsecase(
		&mockReportReportRepo{},
		&mockReportExpRepo{},
		metricRepo,
	)
	h := NewReportHandler(uc)

	r := gin.New()
	r.GET("/metrics/catalog", h.GetMetricCatalog)

	req := httptest.NewRequest(http.MethodGet, "/metrics/catalog", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var list []domain.Metric
	require.NoError(t, decodeJSON(w, &list))
	require.Len(t, list, 1)
	assert.Equal(t, "conversion_rate", list[0].Name)
}

func TestReportHandler_GetReport_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expID := "exp-123"
	exp := &domain.Experiment{
		ID:      expID,
		Name:    "Test Exp",
		FlagKey: "flag1",
		Variants: []domain.Variant{
			{ID: "v1", Key: "control", Value: "off", Weight: 50, IsControl: true},
			{ID: "v2", Key: "test", Value: "on", Weight: 50, IsControl: false},
		},
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	expRepo := &mockReportExpRepo{experiment: exp}
	uc := usecase.NewReportUsecase(&mockReportReportRepo{}, expRepo, &mockReportMetricRepo{})
	h := NewReportHandler(uc)
	r := gin.New()
	r.GET("/experiments/:id/report", h.GetReport)

	req := httptest.NewRequest(http.MethodGet, "/experiments/"+expID+"/report", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var report domain.ExperimentReport
	require.NoError(t, decodeJSON(w, &report))
	assert.Equal(t, expID, report.ExperimentID)
	assert.Equal(t, "Test Exp", report.ExperimentName)
	require.Len(t, report.Variants, 2)
}

func TestReportHandler_GetReport_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	expRepo := &mockReportExpRepo{experiment: nil}
	uc := usecase.NewReportUsecase(&mockReportReportRepo{}, expRepo, &mockReportMetricRepo{})
	h := NewReportHandler(uc)
	r := gin.New()
	r.GET("/experiments/:id/report", h.GetReport)

	req := httptest.NewRequest(http.MethodGet, "/experiments/nonexistent-id/report", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func decodeJSON(r *httptest.ResponseRecorder, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
