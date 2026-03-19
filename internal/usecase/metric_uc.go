package usecase

import (
	"context"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type MetricUsecase struct {
	repo repository.MetricRepository
}

func NewMetricUsecase(repo repository.MetricRepository) *MetricUsecase {
	return &MetricUsecase{repo: repo}
}

// GetCatalog возвращает все метрики из БД
func (uc *MetricUsecase) GetCatalog(ctx context.Context) ([]domain.Metric, error) {
	return uc.repo.List(ctx)
}

// Create добавляет новую метрику в каталог
func (uc *MetricUsecase) Create(ctx context.Context, m *domain.Metric) error {
	if m.Name == "" {
		return fmt.Errorf("%w: название обязательно", domain.ErrInvalidInput)
	}
	if m.AggregationType == "" {
		return fmt.Errorf("%w: тип агрегации обязателен", domain.ErrInvalidInput)
	}
	validTypes := map[string]struct{}{"count": {}, "rate": {}, "avg": {}, "p95": {}}
	if _, ok := validTypes[m.AggregationType]; !ok {
		return fmt.Errorf("%w: тип агрегации должен быть count, rate, avg или p95", domain.ErrInvalidInput)
	}
	existing, err := uc.repo.GetByName(ctx, m.Name)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("%w: метрика %q уже существует", domain.ErrInvalidInput, m.Name)
	}
	return uc.repo.Create(ctx, m)
}

// Update обновляет существующую метрику
func (uc *MetricUsecase) Update(ctx context.Context, m *domain.Metric) error {
	return uc.repo.Update(ctx, m)
}
