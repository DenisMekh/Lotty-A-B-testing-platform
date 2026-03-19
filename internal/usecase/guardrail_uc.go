package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/metrics"
	"github.com/lotty-org/lotty/internal/repository"
)

type GuardrailUseCase struct {
	guardrailRepo repository.GuardrailRepository
	eventRepo     repository.EventRepository
	expRepo       repository.ExperimentRepository
	auditRepo     repository.AuditLogRepository
	metricRepo    repository.MetricRepository
}

func NewGuardrailUseCase(
	guardrailRepo repository.GuardrailRepository,
	eventRepo repository.EventRepository,
	expRepo repository.ExperimentRepository,
	auditRepo repository.AuditLogRepository,
	metricRepo repository.MetricRepository,
) *GuardrailUseCase {
	return &GuardrailUseCase{
		guardrailRepo: guardrailRepo,
		eventRepo:     eventRepo,
		expRepo:       expRepo,
		auditRepo:     auditRepo,
		metricRepo:    metricRepo,
	}
}

func (uc *GuardrailUseCase) AddRule(ctx context.Context, experimentID string, gr *domain.GuardrailRule) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusDraft {
		return domain.ErrInvalidInput
	}
	metric, err := uc.metricRepo.GetByName(ctx, gr.MetricKey)
	if err != nil || metric == nil {
		return fmt.Errorf("%w: метрика %q не найдена в каталоге", domain.ErrInvalidInput, gr.MetricKey)
	}
	if gr.Threshold <= 0 || gr.WindowMinutes <= 0 {
		return domain.ErrInvalidInput
	}
	if gr.Action != domain.GuardrailActionPause && gr.Action != domain.GuardrailActionRollback {
		return domain.ErrInvalidInput
	}
	gr.ExperimentID = experimentID
	return uc.guardrailRepo.Create(ctx, gr)
}

func (uc *GuardrailUseCase) ListRules(ctx context.Context, experimentID string) ([]domain.GuardrailRule, error) {
	return uc.guardrailRepo.ListByExperiment(ctx, experimentID)
}

// ListTriggers возвращает историю срабатываний guardrails для эксперимента
func (uc *GuardrailUseCase) ListTriggers(ctx context.Context, experimentID string) ([]domain.GuardrailTrigger, error) {
	return uc.guardrailRepo.ListTriggersByExperiment(ctx, experimentID)
}

func (uc *GuardrailUseCase) Delete(ctx context.Context, experimentID, guardrailID string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusDraft {
		return domain.ErrInvalidInput
	}
	rule, err := uc.guardrailRepo.GetByID(ctx, guardrailID)
	if err != nil {
		return err
	}
	if rule.ExperimentID != experimentID {
		return domain.ErrNotFound
	}
	return uc.guardrailRepo.Delete(ctx, guardrailID)
}

func (uc *GuardrailUseCase) Update(ctx context.Context, experimentID string, gr *domain.GuardrailRule) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusDraft {
		return domain.ErrInvalidInput
	}
	existing, err := uc.guardrailRepo.GetByID(ctx, gr.ID)
	if err != nil {
		return err
	}
	if existing.ExperimentID != experimentID {
		return domain.ErrNotFound
	}
	metric, err := uc.metricRepo.GetByName(ctx, gr.MetricKey)
	if err != nil || metric == nil {
		return fmt.Errorf("%w: метрика %q не найдена в каталоге", domain.ErrInvalidInput, gr.MetricKey)
	}
	if gr.Threshold <= 0 || gr.WindowMinutes <= 0 {
		return domain.ErrInvalidInput
	}
	if gr.Action != domain.GuardrailActionPause && gr.Action != domain.GuardrailActionRollback {
		return domain.ErrInvalidInput
	}
	return uc.guardrailRepo.Update(ctx, gr)
}

func (uc *GuardrailUseCase) Check(ctx context.Context) error {
	rules, err := uc.guardrailRepo.ListRulesForRunningExperiments(ctx)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if err := uc.checkRule(ctx, &rule); err != nil {
			slog.Error("guardrail check failed", "rule_id", rule.ID, "experiment_id", rule.ExperimentID, "error", err)
		}
	}
	return nil
}

func (uc *GuardrailUseCase) checkRule(ctx context.Context, rule *domain.GuardrailRule) error {
	since := time.Now().Add(-time.Duration(rule.WindowMinutes) * time.Minute)

	value, err := uc.computeMetric(ctx, rule.ExperimentID, rule.MetricKey, since)
	if err != nil {
		return err
	}

	if value <= rule.Threshold {
		return nil
	}

	trigger := &domain.GuardrailTrigger{
		GuardrailRuleID: rule.ID,
		ExperimentID:    rule.ExperimentID,
		MetricKey:       rule.MetricKey,
		Threshold:       rule.Threshold,
		ActualValue:     value,
		WindowMinutes:   rule.WindowMinutes,
		ActionTaken:     rule.Action,
	}
	if err := uc.guardrailRepo.CreateTrigger(ctx, trigger); err != nil {
		return err
	}
	metrics.GuardrailTriggersTotal.Inc()

	details := map[string]interface{}{
		"metric_key":        rule.MetricKey,
		"threshold":         rule.Threshold,
		"actual_value":      value,
		"window_minutes":    rule.WindowMinutes,
		"action":            string(rule.Action),
		"triggered_at":      trigger.TriggeredAt,
		"guardrail_rule_id": rule.ID,
	}
	if err := uc.auditRepo.Create(ctx, &domain.AuditEntry{
		EntityType: "guardrail_trigger",
		EntityID:   rule.ExperimentID,
		Action:     "guardrail_triggered",
		Details:    details,
	}); err != nil {
		return err
	}

	switch rule.Action {
	case domain.GuardrailActionPause:
		exp, err := uc.expRepo.GetByID(ctx, rule.ExperimentID)
		if err != nil {
			return err
		}
		exp.Status = domain.StatusPaused
		exp.PausedByGuardrail = true
		return uc.expRepo.Update(ctx, exp)
	case domain.GuardrailActionRollback:
		return uc.expRepo.SetGuardrailRollback(ctx, rule.ExperimentID, true)
	default:
		return nil
	}
}

func (uc *GuardrailUseCase) computeMetric(ctx context.Context, experimentID, metricKey string, since time.Time) (float64, error) {
	switch metricKey {
	case "error_rate":
		exposureCount, err := uc.eventRepo.CountAttributedByExperimentAndType(ctx, experimentID, "exposure", since)
		if err != nil {
			return 0, err
		}
		if exposureCount == 0 {
			return 0, nil
		}
		errorCount, err := uc.eventRepo.CountAttributedByExperimentAndType(ctx, experimentID, "error", since)
		if err != nil {
			return 0, err
		}
		return float64(errorCount) / float64(exposureCount), nil
	case "latency_avg":
		values, err := uc.eventRepo.GetAttributedLatencyValuesByExperiment(ctx, experimentID, since)
		if err != nil {
			return 0, err
		}
		if len(values) == 0 {
			return 0, nil
		}
		var sum float64
		for _, v := range values {
			sum += v
		}
		return sum / float64(len(values)), nil
	case "latency_p95":
		values, err := uc.eventRepo.GetAttributedLatencyValuesByExperiment(ctx, experimentID, since)
		if err != nil {
			return 0, err
		}
		if len(values) == 0 {
			return 0, nil
		}
		sort.Float64s(values)
		idx := int(float64(len(values)) * 0.95)
		if idx >= len(values) {
			idx = len(values) - 1
		}
		return values[idx], nil
	default:
		return 0, nil
	}
}
