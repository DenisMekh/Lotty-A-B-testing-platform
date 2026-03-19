package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestMetricCreate_Succeeds(t *testing.T) {
	repo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
	uc := NewMetricUsecase(repo)

	m := &domain.Metric{Name: "new_metric", AggregationType: "count"}
	err := uc.Create(context.Background(), m)
	require.NoError(t, err)
	assert.Equal(t, "metric-new_metric", m.ID)
}

func TestMetricCreate_ReturnsError_WhenEmptyName(t *testing.T) {
	repo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
	uc := NewMetricUsecase(repo)

	m := &domain.Metric{AggregationType: "count"}
	err := uc.Create(context.Background(), m)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestMetricCreate_ReturnsError_WhenEmptyAggregationType(t *testing.T) {
	repo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
	uc := NewMetricUsecase(repo)

	m := &domain.Metric{Name: "test"}
	err := uc.Create(context.Background(), m)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestMetricCreate_ReturnsError_WhenInvalidAggregationType(t *testing.T) {
	repo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
	uc := NewMetricUsecase(repo)

	m := &domain.Metric{Name: "test", AggregationType: "median"}
	err := uc.Create(context.Background(), m)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "агрегации")
}

func TestMetricCreate_ReturnsError_WhenDuplicate(t *testing.T) {
	repo := &mockMetricRepo{metrics: map[string]*domain.Metric{
		"existing": {Name: "existing", AggregationType: "count"},
	}}
	uc := NewMetricUsecase(repo)

	m := &domain.Metric{Name: "existing", AggregationType: "count"}
	err := uc.Create(context.Background(), m)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "уже существует")
}

func TestMetricGetCatalog(t *testing.T) {
	repo := &mockMetricRepo{
		list: []domain.Metric{
			{Name: "error_rate", AggregationType: "rate"},
			{Name: "latency_avg", AggregationType: "avg"},
		},
	}
	uc := NewMetricUsecase(repo)

	catalog, err := uc.GetCatalog(context.Background())
	require.NoError(t, err)
	assert.Len(t, catalog, 2)
}

func TestMetricCreate_AllValidAggregationTypes(t *testing.T) {
	for _, aggType := range []string{"count", "rate", "avg", "p95"} {
		t.Run(aggType, func(t *testing.T) {
			repo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
			uc := NewMetricUsecase(repo)
			m := &domain.Metric{Name: "test_" + aggType, AggregationType: aggType}
			err := uc.Create(context.Background(), m)
			require.NoError(t, err)
		})
	}
}
