package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestGetReport_ReturnsVariantBreakdown(t *testing.T) {
	now := time.Now()
	started := now.Add(-1 * time.Hour)
	exp := &domain.Experiment{
		ID:        "exp-1",
		Name:      "Test Experiment",
		Status:    domain.StatusRunning,
		StartedAt: &started,
		Variants: []domain.Variant{
			{ID: "ctl", Key: "control", IsControl: true},
			{ID: "trt", Key: "treatment", IsControl: false},
		},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reportRepo := &mockReportRepo{
		subjectCounts: map[string]int{
			"exp-1|ctl": 100,
			"exp-1|trt": 100,
		},
		eventCounts: map[string]int{
			"exp-1|ctl|exposure":   100,
			"exp-1|ctl|conversion": 20,
			"exp-1|ctl|error":      5,
			"exp-1|trt|exposure":   100,
			"exp-1|trt|conversion": 30,
			"exp-1|trt|error":      3,
		},
		latencyValues: map[string][]float64{
			"exp-1|ctl": {10, 20, 30, 40, 50},
			"exp-1|trt": {5, 10, 15, 20, 25},
		},
	}
	metricRepo := &mockMetricRepo{}
	uc := NewReportUsecase(reportRepo, expRepo, metricRepo)

	report, err := uc.GetReport(context.Background(), "exp-1", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "exp-1", report.ExperimentID)
	assert.Equal(t, "Test Experiment", report.ExperimentName)
	require.Len(t, report.Variants, 2)

	// Проверяем control
	ctl := report.Variants[0]
	assert.Equal(t, "ctl", ctl.VariantID)
	assert.True(t, ctl.IsControl)
	assert.Equal(t, 100, ctl.SubjectCount)
	assert.Len(t, ctl.Metrics, 6)

	// Проверяем метрики control
	metricsMap := make(map[string]float64)
	for _, m := range ctl.Metrics {
		metricsMap[m.Key] = m.Value
	}
	assert.Equal(t, float64(100), metricsMap["exposure_count"])
	assert.Equal(t, float64(20), metricsMap["conversion_count"])
	assert.InDelta(t, 0.2, metricsMap["conversion_rate"], 0.001)
	assert.InDelta(t, 0.05, metricsMap["error_rate"], 0.001)
}

func TestGetReport_WithPeriodFilter(t *testing.T) {
	now := time.Now()
	started := now.Add(-24 * time.Hour)
	exp := &domain.Experiment{
		ID: "exp-1", Name: "T", StartedAt: &started,
		Variants: []domain.Variant{{ID: "v1", Key: "c", IsControl: true}},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reportRepo := &mockReportRepo{
		subjectCounts: map[string]int{"exp-1|v1": 50},
		eventCounts:   map[string]int{"exp-1|v1|exposure": 50, "exp-1|v1|conversion": 10, "exp-1|v1|error": 0},
		latencyValues: map[string][]float64{},
	}
	metricRepo := &mockMetricRepo{}
	uc := NewReportUsecase(reportRepo, expRepo, metricRepo)

	from := now.Add(-2 * time.Hour)
	to := now
	report, err := uc.GetReport(context.Background(), "exp-1", &from, &to)
	require.NoError(t, err)

	// Проверяем что период фильтра применился
	assert.True(t, report.Period.From.Equal(from))
	assert.True(t, report.Period.To.Equal(to))
}

func TestGetReport_ZeroExposures_NoNaN(t *testing.T) {
	now := time.Now()
	exp := &domain.Experiment{
		ID: "exp-1", Name: "T", CreatedAt: now,
		Variants: []domain.Variant{{ID: "v1", Key: "c", IsControl: true}},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reportRepo := &mockReportRepo{
		subjectCounts: map[string]int{},
		eventCounts:   map[string]int{},
		latencyValues: map[string][]float64{},
	}
	metricRepo := &mockMetricRepo{}
	uc := NewReportUsecase(reportRepo, expRepo, metricRepo)

	report, err := uc.GetReport(context.Background(), "exp-1", nil, nil)
	require.NoError(t, err)
	require.Len(t, report.Variants, 1)

	// Все метрики должны быть 0, без NaN/деления на ноль
	for _, m := range report.Variants[0].Metrics {
		assert.False(t, m.Value != m.Value, "NaN detected for metric %s", m.Key)
		assert.GreaterOrEqual(t, m.Value, float64(0))
	}
}

func TestGetMetricCatalog(t *testing.T) {
	metricRepo := &mockMetricRepo{list: []domain.Metric{
		{Name: "error_rate", AggregationType: "rate"},
	}}
	uc := NewReportUsecase(&mockReportRepo{}, &mockExpRepo{experiments: map[string]*domain.Experiment{}}, metricRepo)

	catalog, err := uc.GetMetricCatalog(context.Background())
	require.NoError(t, err)
	assert.Len(t, catalog, 1)
	assert.Equal(t, "error_rate", catalog[0].Name)
}
