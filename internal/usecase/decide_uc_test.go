package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestDecide_ReturnsDefault_WhenNoExperiment(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	decRepo := &mockDecisionRepo{bySubjectFlag: map[string]*domain.DecisionRecord{}}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", nil, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "flag_a", result.Decisions[0].FlagKey)
	assert.Equal(t, "off", result.Decisions[0].Value)
	assert.Equal(t, "default", result.Decisions[0].Reason)
	assert.Nil(t, result.Decisions[0].ExperimentID)
}

func TestDecide_ReturnsExisting_WhenIdempotent(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	expID := "exp-1"
	variantID := "var-ctl"
	existing := &domain.DecisionRecord{
		ID:            "dec-existing",
		SubjectID:     "sub1",
		FlagKey:       "flag_a",
		ExperimentID:  &expID,
		VariantID:     &variantID,
		ConfigVersion: 1,
		Reason:        "experiment",
	}
	exp := &domain.Experiment{
		ID:            expID,
		FlagKey:       "flag_a",
		Status:        domain.StatusRunning,
		ConfigVersion: 1,
		Variants:      []domain.Variant{{ID: "var-ctl", Value: "A", IsControl: true}, {ID: "var-b", Value: "B", IsControl: false}},
	}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{expID: exp}}
	decRepo := &mockDecisionRepo{
		bySubjectFlag: map[string]*domain.DecisionRecord{"sub1|flag_a|1": existing},
		activeCount:   map[string]int{"sub1": 1},
	}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", nil, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "dec-existing", result.Decisions[0].DecisionID)
	assert.Equal(t, "A", result.Decisions[0].Value)
	assert.Equal(t, "experiment", result.Decisions[0].Reason)
	assert.Equal(t, 0, len(decRepo.saved))
}

func TestDecide_ReturnsDefault_WhenMaxActiveExceeded(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "flag_a", Status: domain.StatusRunning, ConfigVersion: 1,
		Variants: []domain.Variant{{ID: "v1", Value: "on", IsControl: true}},
	}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	decRepo := &mockDecisionRepo{
		bySubjectFlag: map[string]*domain.DecisionRecord{},
		activeCount:   map[string]int{"sub1": 3},
	}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{MaxActiveExperiments: 2}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", nil, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "off", result.Decisions[0].Value)
	assert.Equal(t, "default", result.Decisions[0].Reason)
}

func TestDecide_ReturnsDefault_WhenCooldownActive(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "flag_a", Status: domain.StatusRunning, ConfigVersion: 1,
		Variants: []domain.Variant{{ID: "v1", Value: "on", IsControl: true}},
	}
	lastPart := &domain.DecisionRecord{CreatedAt: time.Now().Add(-1 * time.Hour)}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	decRepo := &mockDecisionRepo{
		bySubjectFlag: map[string]*domain.DecisionRecord{},
		activeCount:   map[string]int{"sub1": 0},
		lastPart:      map[string]*domain.DecisionRecord{"sub1": lastPart},
	}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{CooldownHours: 2}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", nil, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "off", result.Decisions[0].Value)
	assert.Equal(t, "default", result.Decisions[0].Reason)
}

func TestDecide_ReturnsControl_WhenGuardrailRollback(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	exp := &domain.Experiment{
		ID:                 "exp-1",
		FlagKey:            "flag_a",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		AudiencePercentage: 100,
		GuardrailRollback:  true,
		Variants:           []domain.Variant{{ID: "ctl", Value: "control_val", IsControl: true}, {ID: "b", Value: "B", IsControl: false}},
	}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	decRepo := &mockDecisionRepo{bySubjectFlag: map[string]*domain.DecisionRecord{}, activeCount: map[string]int{"sub1": 0}}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", nil, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "control_val", result.Decisions[0].Value)
	assert.Equal(t, "ctl", *result.Decisions[0].VariantID)
	assert.Equal(t, "experiment", result.Decisions[0].Reason)
}

func TestDecide_ReturnsDefault_WhenTargetingFilterFails(t *testing.T) {
	flag := domain.FeatureFlag{Key: "flag_a", DefaultValue: "off"}
	exp := &domain.Experiment{
		ID:                 "exp-1",
		FlagKey:            "flag_a",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		AudiencePercentage: 100,
		TargetingRules: &domain.TargetingRule{Operator: domain.OpAND, Conditions: []domain.TargetingRule{
			{Operator: domain.OpEq, Attribute: "country", Op: domain.OpEq, Value: "US"},
		}},
		Variants: []domain.Variant{{ID: "v1", Value: "on", IsControl: true}},
	}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"flag_a": flag}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	decRepo := &mockDecisionRepo{bySubjectFlag: map[string]*domain.DecisionRecord{}, activeCount: map[string]int{"sub1": 0}}

	conflictAudit := &mockConflictAuditRepo{}
	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "sub1", map[string]interface{}{"country": "RU"}, []string{"flag_a"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 1)
	assert.Equal(t, "off", result.Decisions[0].Value)
	assert.Equal(t, "default", result.Decisions[0].Reason)
}
