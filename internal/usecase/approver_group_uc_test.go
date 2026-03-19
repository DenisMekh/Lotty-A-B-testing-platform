package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestApproverGroupUsecase_Create_Success(t *testing.T) {
	userRepo := &mockUserRepo{users: map[string]*domain.User{"exp-1": {ID: "exp-1", Role: domain.RoleExperimenter}}}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{}}
	uc := NewApproverGroupUsecase(approverRepo, userRepo)

	g := &domain.ApproverGroup{
		ExperimenterID: "exp-1",
		MinApprovals:   1,
		ApproverIDs:    []string{"apr-1"},
	}
	err := uc.Create(context.Background(), string(domain.RoleAdmin), g)
	require.NoError(t, err)
}

func TestApproverGroupUsecase_Create_Forbidden(t *testing.T) {
	uc := NewApproverGroupUsecase(&mockApproverRepo{}, &mockUserRepo{})

	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 1}
	err := uc.Create(context.Background(), "viewer", g)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestApproverGroupUsecase_Create_InvalidMinApprovals(t *testing.T) {
	uc := NewApproverGroupUsecase(&mockApproverRepo{}, &mockUserRepo{})

	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 0}
	err := uc.Create(context.Background(), string(domain.RoleAdmin), g)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestApproverGroupUsecase_Create_AlreadyExists(t *testing.T) {
	userRepo := &mockUserRepo{users: map[string]*domain.User{"e1": {ID: "e1"}}}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{
		"e1": {ExperimenterID: "e1", MinApprovals: 1},
	}}
	uc := NewApproverGroupUsecase(approverRepo, userRepo)

	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 2}
	err := uc.Create(context.Background(), string(domain.RoleAdmin), g)
	assert.True(t, errors.Is(err, domain.ErrAlreadyExists))
}

func TestApproverGroupUsecase_GetByExperimenterID_AsSelf(t *testing.T) {
	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 1}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"e1": g}}
	uc := NewApproverGroupUsecase(approverRepo, &mockUserRepo{})

	got, err := uc.GetByExperimenterID(context.Background(), "e1", "e1")
	require.NoError(t, err)
	assert.Equal(t, 1, got.MinApprovals)
}

func TestApproverGroupUsecase_GetByExperimenterID_EmptyCaller(t *testing.T) {
	uc := NewApproverGroupUsecase(&mockApproverRepo{}, &mockUserRepo{})

	_, err := uc.GetByExperimenterID(context.Background(), "e1", "")
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestApproverGroupUsecase_GetByExperimenterID_AsAdmin(t *testing.T) {
	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 1}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"e1": g}}
	userRepo := &mockUserRepo{users: map[string]*domain.User{"admin-1": {ID: "admin-1", Role: domain.RoleAdmin}}}
	uc := NewApproverGroupUsecase(approverRepo, userRepo)

	got, err := uc.GetByExperimenterID(context.Background(), "e1", "admin-1")
	require.NoError(t, err)
	assert.Equal(t, 1, got.MinApprovals)
}

func TestApproverGroupUsecase_Update_Success(t *testing.T) {
	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 1}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"e1": g}}
	uc := NewApproverGroupUsecase(approverRepo, &mockUserRepo{})

	err := uc.Update(context.Background(), string(domain.RoleAdmin), "e1", 2, []string{"a1", "a2"})
	require.NoError(t, err)
}

func TestApproverGroupUsecase_Update_Forbidden(t *testing.T) {
	uc := NewApproverGroupUsecase(&mockApproverRepo{}, &mockUserRepo{})

	err := uc.Update(context.Background(), "experimenter", "e1", 2, nil)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestApproverGroupUsecase_Update_InvalidMinApprovals(t *testing.T) {
	g := &domain.ApproverGroup{ExperimenterID: "e1", MinApprovals: 1}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"e1": g}}
	uc := NewApproverGroupUsecase(approverRepo, &mockUserRepo{})

	err := uc.Update(context.Background(), string(domain.RoleAdmin), "e1", 0, nil)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}
