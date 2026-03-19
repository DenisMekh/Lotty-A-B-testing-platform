package usecase

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

type mockConflictAuditRecorder struct {
	inserted []*domain.ConflictAuditEntry
}

func (m *mockConflictAuditRecorder) Insert(_ context.Context, e *domain.ConflictAuditEntry) error {
	cp := *e
	if e.LoserExperimentIDs != nil {
		cp.LoserExperimentIDs = append([]string{}, e.LoserExperimentIDs...)
	}
	m.inserted = append(m.inserted, &cp)
	return nil
}

func TestDecide_ConflictResolution_ThreeExperimentsSameDomain(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "demo-secret-123")
	defer os.Unsetenv("CONFLICT_SECRET")

	exp1 := &domain.Experiment{
		ID:                 "exp-111",
		FlagKey:            "checkout_v2",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		ConflictDomains:    []string{"checkout"},
		ConflictPolicy:     domain.PolicyPriority,
		Priority:           10,
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "A", Value: "A", Weight: 50, IsControl: true}, {ID: "v2", Key: "B", Value: "B", Weight: 50, IsControl: false}},
	}
	exp2 := &domain.Experiment{
		ID:                 "exp-222",
		FlagKey:            "promo_banner",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		ConflictDomains:    []string{"checkout"},
		ConflictPolicy:     domain.PolicyPriority,
		Priority:           5,
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "B", Value: "B", Weight: 100, IsControl: true}},
	}
	exp3 := &domain.Experiment{
		ID:                 "exp-333",
		FlagKey:            "extra_flag",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		ConflictDomains:    []string{"checkout"},
		ConflictPolicy:     domain.PolicyPriority,
		Priority:           1,
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "C", Value: "C", Weight: 100, IsControl: true}},
	}

	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"checkout_v2":  {Key: "checkout_v2", DefaultValue: "default"},
		"promo_banner": {Key: "promo_banner", DefaultValue: "default"},
		"extra_flag":   {Key: "extra_flag", DefaultValue: "default"},
	}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{
		"exp-111": exp1,
		"exp-222": exp2,
		"exp-333": exp3,
	}}
	decRepo := &mockDecisionRepo{bySubjectFlag: map[string]*domain.DecisionRecord{}, activeCount: map[string]int{"u-01": 0}}
	conflictAudit := &mockConflictAuditRecorder{inserted: make([]*domain.ConflictAuditEntry, 0)}

	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{Secret: "demo-secret-123"})
	ctx := context.Background()

	result, err := uc.Decide(ctx, "u-01", map[string]interface{}{"country": "LV"}, []string{"checkout_v2", "promo_banner", "extra_flag"})
	require.NoError(t, err)
	require.Len(t, result.Decisions, 3)

	winnerFlag := ""
	loserFlags := make(map[string]bool)
	for _, d := range result.Decisions {
		if d.Applied {
			winnerFlag = d.FlagKey
			assert.NotEmpty(t, d.DecisionID)
		} else if d.Reason == "not_applied_conflict" {
			loserFlags[d.FlagKey] = true
			assert.Empty(t, d.DecisionID)
		}
	}
	assert.Equal(t, "checkout_v2", winnerFlag)
	assert.True(t, loserFlags["promo_banner"])
	assert.True(t, loserFlags["extra_flag"])

	require.Len(t, result.ConflictsResolved, 1)
	cr := result.ConflictsResolved[0]
	assert.Equal(t, "checkout", cr.Domain)
	assert.Equal(t, "exp-111", cr.Winner)
	assert.ElementsMatch(t, []string{"exp-222", "exp-333"}, cr.Losers)
	assert.Equal(t, "priority", cr.Policy)
	assert.Equal(t, "higher_priority", cr.Reason)
	assert.NotEmpty(t, cr.DecisionID)

	require.Len(t, conflictAudit.inserted, 1)
	audit := conflictAudit.inserted[0]
	assert.Equal(t, "u-01", audit.SubjectID)
	assert.Equal(t, "checkout", audit.Domain)
	assert.Equal(t, "exp-111", audit.WinnerExperimentID)
	assert.ElementsMatch(t, []string{"exp-222", "exp-333"}, audit.LoserExperimentIDs)
}

func TestDecide_ConflictResolution_RepeatedCallSameWinner(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "demo-secret-123")
	defer os.Unsetenv("CONFLICT_SECRET")

	exp1 := &domain.Experiment{
		ID:                 "exp-a",
		FlagKey:            "f1",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		ConflictDomains:    []string{"d1"},
		ConflictPolicy:     domain.PolicyMutualExclusion,
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "A", Value: "A", Weight: 100, IsControl: true}},
	}
	exp2 := &domain.Experiment{
		ID:                 "exp-b",
		FlagKey:            "f2",
		Status:             domain.StatusRunning,
		ConfigVersion:      1,
		ConflictDomains:    []string{"d1"},
		ConflictPolicy:     domain.PolicyMutualExclusion,
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "B", Value: "B", Weight: 100, IsControl: true}},
	}

	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f1": {Key: "f1", DefaultValue: "def"},
		"f2": {Key: "f2", DefaultValue: "def"},
	}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-a": exp1, "exp-b": exp2}}
	decRepo := &mockDecisionRepo{bySubjectFlag: map[string]*domain.DecisionRecord{}, activeCount: map[string]int{"u-01": 0}}
	conflictAudit := &mockConflictAuditRecorder{}

	uc := NewDecideUseCase(flagRepo, expRepo, decRepo, conflictAudit, domain.ParticipationPolicy{}, ConflictConfig{Secret: "demo-secret"})
	ctx := context.Background()

	res1, err := uc.Decide(ctx, "u-01", nil, []string{"f1", "f2"})
	require.NoError(t, err)
	winner1 := ""
	for _, d := range res1.Decisions {
		if d.Applied {
			winner1 = d.FlagKey
		}
	}

	res2, err := uc.Decide(ctx, "u-01", nil, []string{"f1", "f2"})
	require.NoError(t, err)
	winner2 := ""
	for _, d := range res2.Decisions {
		if d.Applied {
			winner2 = d.FlagKey
		}
	}

	assert.Equal(t, winner1, winner2, "повторный вызов /decide для того же subject должен вернуть того же победителя")
}
