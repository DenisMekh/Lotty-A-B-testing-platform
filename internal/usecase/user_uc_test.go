package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestUserUsecase_CreateUser_Success(t *testing.T) {
	repo := &mockUserRepo{users: map[string]*domain.User{}}
	uc := NewUserUsecase(repo)

	u, err := uc.CreateUser(context.Background(), string(domain.RoleAdmin), "alice", domain.RoleExperimenter)
	require.NoError(t, err)
	assert.Equal(t, "alice", u.Username)
}

func TestUserUsecase_CreateUser_Forbidden(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), "viewer", "alice", domain.RoleExperimenter)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestUserUsecase_CreateUser_EmptyUsername(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), string(domain.RoleAdmin), "", domain.RoleExperimenter)
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestUserUsecase_CreateUser_InvalidRole(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), string(domain.RoleAdmin), "alice", domain.Role("invalid"))
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestUserUsecase_CreateUser_UniqueViolation(t *testing.T) {
	repo := &mockUserRepo{createUniqueViol: true}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), string(domain.RoleAdmin), "alice", domain.RoleExperimenter)
	assert.True(t, errors.Is(err, domain.ErrAlreadyExists))
}

func TestUserUsecase_ListUsers(t *testing.T) {
	repo := &mockUserRepo{users: map[string]*domain.User{}}
	uc := NewUserUsecase(repo)

	list, err := uc.ListUsers(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, list)
	assert.Len(t, list, 0)
}

func TestUserUsecase_GetUser(t *testing.T) {
	u := &domain.User{ID: "u1", Username: "alice"}
	repo := &mockUserRepo{users: map[string]*domain.User{"u1": u}}
	uc := NewUserUsecase(repo)

	got, err := uc.GetUser(context.Background(), "u1")
	require.NoError(t, err)
	assert.Equal(t, "alice", got.Username)
}

func TestUserUsecase_UpdateRole_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	err := uc.UpdateRole(context.Background(), string(domain.RoleAdmin), "u1", domain.RoleApprover)
	require.NoError(t, err)
}

func TestUserUsecase_UpdateRole_Forbidden(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	err := uc.UpdateRole(context.Background(), "viewer", "u1", domain.RoleApprover)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestUserUsecase_UpdateRole_InvalidRole(t *testing.T) {
	repo := &mockUserRepo{}
	uc := NewUserUsecase(repo)

	err := uc.UpdateRole(context.Background(), string(domain.RoleAdmin), "u1", domain.Role("invalid"))
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}
