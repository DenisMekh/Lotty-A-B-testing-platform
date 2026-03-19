package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type ReportUsecase struct {
	reportRepo     repository.ReportRepository
	experimentRepo repository.ExperimentRepository
	metricRepo     repository.MetricRepository
}

func NewReportUsecase(reportRepo repository.ReportRepository, experimentRepo repository.ExperimentRepository, metricRepo repository.MetricRepository) *ReportUsecase {
	return &ReportUsecase{
		reportRepo:     reportRepo,
		experimentRepo: experimentRepo,
		metricRepo:     metricRepo,
	}
}

// GetMetricCatalog возвращает каталог метрик из БД
func (uc *ReportUsecase) GetMetricCatalog(ctx context.Context) ([]domain.Metric, error) {
	return uc.metricRepo.List(ctx)
}

func (uc *ReportUsecase) GetReport(ctx context.Context, experimentID string, from, to *time.Time) (*domain.ExperimentReport, error) {
	exp, err := uc.experimentRepo.GetByID(ctx, experimentID)
	if err != nil {
		return nil, err
	}

	period := uc.resolvePeriod(exp, from, to)

	report := &domain.ExperimentReport{
		ExperimentID:   exp.ID,
		ExperimentName: exp.Name,
		Period:         domain.ReportPeriod{From: period.From, To: period.To},
		Variants:       make([]domain.VariantReport, 0, len(exp.Variants)),
	}

	for _, v := range exp.Variants {
		vr, err := uc.computeVariantReport(ctx, experimentID, &v, period.From, period.To)
		if err != nil {
			return nil, err
		}
		report.Variants = append(report.Variants, *vr)
	}

	return report, nil
}

type periodBounds struct {
	From, To time.Time
}

func (uc *ReportUsecase) resolvePeriod(exp *domain.Experiment, from, to *time.Time) periodBounds {
	start := exp.CreatedAt
	if exp.StartedAt != nil {
		start = *exp.StartedAt
	}
	end := time.Now()

	if from != nil && !from.IsZero() {
		start = *from
	}
	if to != nil && !to.IsZero() {
		end = *to
	}
	if end.Before(start) {
		end = start
	}
	return periodBounds{From: start, To: end}
}

func (uc *ReportUsecase) computeVariantReport(ctx context.Context, experimentID string, v *domain.Variant, from, to time.Time) (*domain.VariantReport, error) {
	subjectCount, err := uc.reportRepo.CountUniqueSubjectsByVariant(ctx, experimentID, v.ID, from, to)
	if err != nil {
		return nil, err
	}

	exposures, err := uc.reportRepo.CountAttributedEventsByVariant(ctx, experimentID, v.ID, "exposure", from, to)
	if err != nil {
		return nil, err
	}
	conversions, err := uc.reportRepo.CountAttributedEventsByVariant(ctx, experimentID, v.ID, "conversion", from, to)
	if err != nil {
		return nil, err
	}
	errors, err := uc.reportRepo.CountAttributedEventsByVariant(ctx, experimentID, v.ID, "error", from, to)
	if err != nil {
		return nil, err
	}

	latencyValues, err := uc.reportRepo.GetAttributedLatencyValuesByVariant(ctx, experimentID, v.ID, from, to)
	if err != nil {
		return nil, err
	}

	metrics := make([]domain.MetricResult, 0, 6)
	metrics = append(metrics, domain.MetricResult{Key: "exposure_count", Value: float64(exposures)})
	metrics = append(metrics, domain.MetricResult{Key: "conversion_count", Value: float64(conversions)})

	var conversionRate, errorRate float64
	if exposures > 0 {
		conversionRate = float64(conversions) / float64(exposures)
		errorRate = float64(errors) / float64(exposures)
	}
	metrics = append(metrics, domain.MetricResult{Key: "conversion_rate", Value: conversionRate})
	metrics = append(metrics, domain.MetricResult{Key: "error_rate", Value: errorRate})

	var latencyAvg, latencyP95 float64
	if len(latencyValues) > 0 {
		var sum float64
		for _, x := range latencyValues {
			sum += x
		}
		latencyAvg = sum / float64(len(latencyValues))
		sort.Float64s(latencyValues)
		idx := int(float64(len(latencyValues)) * 0.95)
		if idx >= len(latencyValues) {
			idx = len(latencyValues) - 1
		}
		latencyP95 = latencyValues[idx]
	}
	metrics = append(metrics, domain.MetricResult{Key: "latency_avg", Value: latencyAvg})
	metrics = append(metrics, domain.MetricResult{Key: "latency_p95", Value: latencyP95})

	return &domain.VariantReport{
		VariantID:    v.ID,
		VariantName:  v.Key,
		IsControl:    v.IsControl,
		SubjectCount: subjectCount,
		Metrics:      metrics,
	}, nil
}
