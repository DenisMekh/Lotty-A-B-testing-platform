package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestEventTypeUsecase_Create_Success(t *testing.T) {
	repo := &mockEventTypeRepo{types: map[string]*domain.EventType{}}
	uc := NewEventTypeUsecase(repo)

	et := &domain.EventType{Name: "click"}
	err := uc.Create(context.Background(), et)
	require.NoError(t, err)
	assert.NotNil(t, et.RequiredFields)
	assert.NotNil(t, et.FieldValidations)
}

func TestEventTypeUsecase_Create_EmptyName(t *testing.T) {
	repo := &mockEventTypeRepo{}
	uc := NewEventTypeUsecase(repo)

	err := uc.Create(context.Background(), &domain.EventType{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "название")
}

func TestEventTypeUsecase_List(t *testing.T) {
	repo := &mockEventTypeRepo{types: map[string]*domain.EventType{}}
	uc := NewEventTypeUsecase(repo)

	list, err := uc.List(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, list)
	assert.Len(t, list, 0)
}
