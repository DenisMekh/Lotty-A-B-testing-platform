package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestAddRule_ReturnsError_WhenExperimentNotDraft(t *testing.T) {
	cases := []struct {
		status domain.ExperimentStatus
	}{
		{domain.StatusRunning},
		{domain.StatusInReview},
		{domain.StatusApproved},
	}
	for _, c := range cases {
		t.Run(string(c.status), func(t *testing.T) {
			exp := &domain.Experiment{ID: "exp-1", Status: c.status}
			expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
			guardrailRepo := &mockGuardrailRepo{}
			uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

			gr := &domain.GuardrailRule{MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause}
			err := uc.AddRule(context.Background(), "exp-1", gr)
			assert.True(t, errors.Is(err, domain.ErrInvalidInput))
		})
	}
}

func TestAddRule_ReturnsError_WhenInvalidMetricKey(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusDraft}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	guardrailRepo := &mockGuardrailRepo{}
	metricRepo := &mockMetricRepo{metrics: map[string]*domain.Metric{}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, metricRepo)

	gr := &domain.GuardrailRule{MetricKey: "invalid_metric", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	err := uc.AddRule(context.Background(), "exp-1", gr)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestAddRule_Succeeds_WhenDraftAndValidMetric(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusDraft}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	guardrailRepo := &mockGuardrailRepo{}
	metricRepo := &mockMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, metricRepo)

	gr := &domain.GuardrailRule{MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	err := uc.AddRule(context.Background(), "exp-1", gr)
	require.NoError(t, err)
	assert.Equal(t, "exp-1", gr.ExperimentID)
}

func TestCheck_CreatesTrigger_WhenThresholdExceeded(t *testing.T) {
	rule := domain.GuardrailRule{
		ID:            "rule-1",
		ExperimentID:  "exp-1",
		MetricKey:     "error_rate",
		Threshold:     0.05,
		WindowMinutes: 5,
		Action:        domain.GuardrailActionPause,
	}
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusRunning}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	eventRepo := &mockEventRepo{
		countByExpType: map[string]int{
			"exp-1|exposure": 100,
			"exp-1|error":    10,
		},
	}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	uc := NewGuardrailUseCase(guardrailRepo, eventRepo, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Check(context.Background())
	require.NoError(t, err)
	require.Len(t, guardrailRepo.createdTriggers, 1)
	assert.Equal(t, "rule-1", guardrailRepo.createdTriggers[0].GuardrailRuleID)
	assert.Equal(t, float64(0.1), guardrailRepo.createdTriggers[0].ActualValue)
	assert.Equal(t, domain.GuardrailActionPause, guardrailRepo.createdTriggers[0].ActionTaken)
}

func TestGuardrailUsecase_Delete_Success(t *testing.T) {
	rule := domain.GuardrailRule{ID: "rule-1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.05, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Delete(context.Background(), "exp-1", "rule-1")
	require.NoError(t, err)
	assert.Len(t, guardrailRepo.rules, 0)
}

func TestGuardrailUsecase_Delete_NotFound(t *testing.T) {
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Delete(context.Background(), "exp-1", "nonexistent")
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestGuardrailUsecase_Delete_WrongExperiment(t *testing.T) {
	rule := domain.GuardrailRule{ID: "rule-1", ExperimentID: "exp-2", MetricKey: "error_rate", Threshold: 0.05, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}, "exp-2": {ID: "exp-2", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Delete(context.Background(), "exp-1", "rule-1")
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestGuardrailUsecase_Delete_NotDraft(t *testing.T) {
	rule := domain.GuardrailRule{ID: "rule-1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.05, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusRunning}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Delete(context.Background(), "exp-1", "rule-1")
	assert.Equal(t, domain.ErrInvalidInput, err)
}

func TestGuardrailUsecase_Update_Success(t *testing.T) {
	rule := domain.GuardrailRule{ID: "rule-1", ExperimentID: "exp-1", MetricKey: "error_rate", Threshold: 0.05, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	metricRepo := &mockMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}, "latency_avg": {Name: "latency_avg"}}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, metricRepo)

	gr := &domain.GuardrailRule{ID: "rule-1", MetricKey: "latency_avg", Threshold: 0.1, WindowMinutes: 10, Action: domain.GuardrailActionRollback}
	err := uc.Update(context.Background(), "exp-1", gr)
	require.NoError(t, err)
	assert.Equal(t, "latency_avg", guardrailRepo.rules[0].MetricKey)
	assert.Equal(t, float64(0.1), guardrailRepo.rules[0].Threshold)
}

func TestGuardrailUsecase_Update_NotFound(t *testing.T) {
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	gr := &domain.GuardrailRule{ID: "nonexistent", MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	err := uc.Update(context.Background(), "exp-1", gr)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestGuardrailUsecase_Update_WrongExperiment(t *testing.T) {
	rule := domain.GuardrailRule{ID: "rule-1", ExperimentID: "exp-2", MetricKey: "error_rate", Threshold: 0.05, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	metricRepo := &mockMetricRepo{metrics: map[string]*domain.Metric{"error_rate": {Name: "error_rate"}}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusDraft}, "exp-2": {ID: "exp-2", Status: domain.StatusDraft}}}
	uc := NewGuardrailUseCase(guardrailRepo, &mockEventRepo{}, expRepo, &mockAuditRepo{}, metricRepo)

	gr := &domain.GuardrailRule{ID: "rule-1", MetricKey: "error_rate", Threshold: 0.1, WindowMinutes: 5, Action: domain.GuardrailActionPause}
	err := uc.Update(context.Background(), "exp-1", gr)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestCheckGuardrails_NoBreach(t *testing.T) {
	rule := domain.GuardrailRule{
		ID:            "rule-1",
		ExperimentID:  "exp-1",
		MetricKey:     "error_rate",
		Threshold:     0.5,
		WindowMinutes: 5,
		Action:        domain.GuardrailActionPause,
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", Status: domain.StatusRunning}}}
	eventRepo := &mockEventRepo{countByExpType: map[string]int{"exp-1|exposure": 100, "exp-1|error": 10}}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	uc := NewGuardrailUseCase(guardrailRepo, eventRepo, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Check(context.Background())
	require.NoError(t, err)
	assert.Len(t, guardrailRepo.createdTriggers, 0)
}

func TestCheckGuardrails_Breach_Rollback(t *testing.T) {
	rule := domain.GuardrailRule{
		ID:            "rule-1",
		ExperimentID:  "exp-1",
		MetricKey:     "error_rate",
		Threshold:     0.05,
		WindowMinutes: 5,
		Action:        domain.GuardrailActionRollback,
	}
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusRunning}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	eventRepo := &mockEventRepo{countByExpType: map[string]int{"exp-1|exposure": 100, "exp-1|error": 10}}
	guardrailRepo := &mockGuardrailRepo{rules: []domain.GuardrailRule{rule}}
	uc := NewGuardrailUseCase(guardrailRepo, eventRepo, expRepo, &mockAuditRepo{}, &mockMetricRepo{})

	err := uc.Check(context.Background())
	require.NoError(t, err)
	require.Len(t, guardrailRepo.createdTriggers, 1)
	assert.Equal(t, domain.GuardrailActionRollback, guardrailRepo.createdTriggers[0].ActionTaken)
}
