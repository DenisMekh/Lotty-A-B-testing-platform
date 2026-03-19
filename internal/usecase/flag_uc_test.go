package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestFlagUsecase_CreateFlag_Success(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	flag := &domain.FeatureFlag{
		Key:          "test_flag",
		ValueType:    domain.ValueTypeString,
		DefaultValue: "default",
	}
	err := uc.CreateFlag(context.Background(), flag)
	require.NoError(t, err)
}

func TestFlagUsecase_CreateFlag_InvalidInput(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	flag := &domain.FeatureFlag{ValueType: domain.ValueTypeString, DefaultValue: "x"}
	err := uc.CreateFlag(context.Background(), flag)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestFlagUsecase_CreateFlag_UniqueViolation(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}, createUniqueViol: true}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	flag := &domain.FeatureFlag{Key: "k", ValueType: domain.ValueTypeString, DefaultValue: "v"}
	err := uc.CreateFlag(context.Background(), flag)
	assert.True(t, errors.Is(err, domain.ErrAlreadyExists))
}

func TestFlagUsecase_GetFlag(t *testing.T) {
	f := domain.FeatureFlag{Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "a"}
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"f1": f}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	got, err := uc.GetFlag(context.Background(), "f1")
	require.NoError(t, err)
	assert.Equal(t, "f1", got.Key)
}

func TestFlagUsecase_ListFlags(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f1": {Key: "f1"},
		"f2": {Key: "f2"},
	}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	list, err := uc.ListFlags(context.Background())
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestFlagUsecase_UpdateDefault_Success(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "old"},
	}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	err := uc.UpdateDefault(context.Background(), "f1", "new")
	require.NoError(t, err)
}

func TestFlagUsecase_UpdateDefault_InvalidType(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f1": {Key: "f1", ValueType: domain.ValueTypeNumber, DefaultValue: float64(1)},
	}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	err := uc.UpdateDefault(context.Background(), "f1", "not_a_number")
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestFlagUsecase_DeleteFlag_Success(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}}}
	expRepo := &mockExpRepo{hasRunning: func(flagKey, excludeID string) bool { return false }}
	uc := NewFlagUsecase(repo, expRepo)

	err := uc.Delete(context.Background(), "f1")
	require.NoError(t, err)
	_, ok := repo.flags["f1"]
	assert.False(t, ok)
}

func TestFlagUsecase_DeleteFlag_NotFound(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	err := uc.Delete(context.Background(), "nonexistent")
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestFlagUsecase_DeleteFlag_ActiveExperiment(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1"}}}
	expRepo := &mockExpRepo{hasRunning: func(flagKey, excludeID string) bool { return flagKey == "f1" }}
	uc := NewFlagUsecase(repo, expRepo)

	err := uc.Delete(context.Background(), "f1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "активные эксперименты")
	_, ok := repo.flags["f1"]
	assert.True(t, ok)
}

func TestFlagUsecase_Update_Success(t *testing.T) {
	desc := "new desc"
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{
		"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "old", Description: "old desc"},
	}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	flag, err := uc.Update(context.Background(), "f1", &desc, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "new desc", flag.Description)
}

func TestFlagUsecase_Update_NotFound(t *testing.T) {
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	_, err := uc.Update(context.Background(), "nonexistent", nil, nil, nil)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}

func TestFlagUsecase_Update_InvalidValueType(t *testing.T) {
	vt := "invalid_type"
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}}}
	uc := NewFlagUsecase(repo, &mockExpRepo{})

	_, err := uc.Update(context.Background(), "f1", nil, &vt, nil)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
	assert.Contains(t, err.Error(), "неверный тип")
}

func TestFlagUsecase_Update_ChangeTypeWithActiveExperiment(t *testing.T) {
	vt := "number"
	repo := &mockFlagRepo{flags: map[string]domain.FeatureFlag{"f1": {Key: "f1", ValueType: domain.ValueTypeString, DefaultValue: "v"}}}
	expRepo := &mockExpRepo{hasRunning: func(flagKey, excludeID string) bool { return flagKey == "f1" }}
	uc := NewFlagUsecase(repo, expRepo)

	_, err := uc.Update(context.Background(), "f1", nil, &vt, float64(42))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "активных экспериментах")
}
