package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestExperimentCreate_Succeeds_WhenValidInput(t *testing.T) {
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"btn_color": {Key: "btn_color", ValueType: domain.ValueTypeString, DefaultValue: "blue"},
	}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	exp := &domain.Experiment{
		Name:               "Test",
		FlagKey:            "btn_color",
		OwnerID:            "user-1",
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Key: "control", Value: "blue", Weight: 50, IsControl: true}, {ID: "v2", Key: "green", Value: "green", Weight: 50}},
	}
	err := uc.Create(context.Background(), "experimenter", exp)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDraft, exp.Status)
}

func TestExperimentCreate_ReturnsError_WhenForbiddenRole(t *testing.T) {
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	exp := &domain.Experiment{
		Name: "T", FlagKey: "f", OwnerID: "u", AudiencePercentage: 100,
		Variants: []domain.Variant{{Value: "a", Weight: 100, IsControl: true}},
	}
	err := uc.Create(context.Background(), "viewer", exp)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestExperimentCreate_ReturnsError_WhenNoVariants(t *testing.T) {
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f": {Key: "f", ValueType: domain.ValueTypeString, DefaultValue: "x"},
	}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	exp := &domain.Experiment{Name: "T", FlagKey: "f", OwnerID: "u", AudiencePercentage: 100, Variants: []domain.Variant{}}
	err := uc.Create(context.Background(), "experimenter", exp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "вариант")
}

func TestExperimentCreate_ReturnsError_WhenVariantTypeMismatch(t *testing.T) {
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f": {Key: "f", ValueType: domain.ValueTypeBoolean, DefaultValue: true},
	}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	exp := &domain.Experiment{
		Name: "T", FlagKey: "f", OwnerID: "u", AudiencePercentage: 100,
		Variants: []domain.Variant{{Key: "v1", Value: "not_bool", Weight: 100, IsControl: true}},
	}
	err := uc.Create(context.Background(), "experimenter", exp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "типу флага")
}

func TestExperimentCreate_ReturnsError_WhenInvalidExperiment(t *testing.T) {
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	// Пустое имя — Validate() должен вернуть ошибку
	exp := &domain.Experiment{
		FlagKey: "f", OwnerID: "u", AudiencePercentage: 100,
		Variants: []domain.Variant{{Value: "a", Weight: 100, IsControl: true}},
	}
	err := uc.Create(context.Background(), "admin", exp)
	assert.Error(t, err)
}

func TestExperimentUpdate_ReturnsError_WhenNotDraft(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Name: "T", FlagKey: "f", Status: domain.StatusRunning, OwnerID: "u", AudiencePercentage: 100}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	flagRepo := &mockFlagRepo{}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	updated := &domain.Experiment{ID: "exp-1", Name: "Updated", FlagKey: "f", Status: domain.StatusRunning, OwnerID: "u", AudiencePercentage: 100}
	err := uc.Update(context.Background(), "experimenter", "u", updated)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "draft")
}

func TestExperimentUpdate_ReturnsError_WhenForbiddenRole(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Name: "T", FlagKey: "f", Status: domain.StatusDraft, OwnerID: "u", AudiencePercentage: 100}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	flagRepo := &mockFlagRepo{}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	updated := &domain.Experiment{ID: "exp-1", Name: "Updated", FlagKey: "f", Status: domain.StatusDraft, OwnerID: "u", AudiencePercentage: 100}
	err := uc.Update(context.Background(), "viewer", "u", updated)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestExperimentUpdate_IncrementsConfigVersion(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Name: "T", FlagKey: "f", Status: domain.StatusDraft, OwnerID: "u", AudiencePercentage: 100, ConfigVersion: 3}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	flagRepo := &mockFlagRepo{}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	updated := &domain.Experiment{ID: "exp-1", Name: "Updated", FlagKey: "f", Status: domain.StatusDraft, OwnerID: "u", AudiencePercentage: 100}
	err := uc.Update(context.Background(), "admin", "u", updated)
	require.NoError(t, err)
	assert.Equal(t, 4, updated.ConfigVersion)
}

func TestExperimentGetByID(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Name: "Test"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	flagRepo := &mockFlagRepo{}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	got, err := uc.GetByID(context.Background(), "exp-1")
	require.NoError(t, err)
	assert.Equal(t, "Test", got.Name)
}

func TestExperimentList(t *testing.T) {
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{}}
	flagRepo := &mockFlagRepo{}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	list, err := uc.List(context.Background())
	require.NoError(t, err)
	assert.Nil(t, list)
}

func Test_Update_Variants(t *testing.T) {
	draftExp := &domain.Experiment{
		ID:                 "exp-1",
		Name:               "T",
		FlagKey:            "btn_color",
		Status:             domain.StatusDraft,
		OwnerID:            "u",
		AudiencePercentage: 100,
		ConfigVersion:      1,
		Variants: []domain.Variant{
			{ID: "v1", Key: "control", Value: "blue", Weight: 50, IsControl: true},
			{ID: "v2", Key: "green", Value: "green", Weight: 50},
		},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": draftExp}}
	flagRepo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"btn_color": {Key: "btn_color", ValueType: domain.ValueTypeString, DefaultValue: "blue"},
	}}
	uc := NewExperimentUsecase(expRepo, flagRepo)

	updated := &domain.Experiment{
		ID:                 "exp-1",
		Name:               "T",
		FlagKey:            "btn_color",
		Status:             domain.StatusDraft,
		OwnerID:            "u",
		AudiencePercentage: 100,
		Variants: []domain.Variant{
			{Key: "control", Value: "blue", Weight: 33.33, IsControl: true},
			{Key: "green", Value: "green", Weight: 33.34},
			{Key: "red", Value: "red", Weight: 33.33},
		},
	}
	err := uc.Update(context.Background(), "admin", "u", updated)
	require.NoError(t, err)
	assert.Equal(t, 2, updated.ConfigVersion)
	require.NotNil(t, expRepo.lastUpdated)
	assert.Len(t, expRepo.lastUpdated.Variants, 3)
	assert.Equal(t, "red", expRepo.lastUpdated.Variants[2].Key)
}
