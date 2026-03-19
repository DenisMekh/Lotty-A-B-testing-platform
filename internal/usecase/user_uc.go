package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) CreateUser(ctx context.Context, callerRole string, username string, role domain.Role) (*domain.User, error) {
	if callerRole != string(domain.RoleAdmin) {
		return nil, domain.ErrForbidden
	}

	if username == "" {
		return nil, fmt.Errorf("%w: имя пользователя обязательно", domain.ErrInvalidInput)
	}
	if !domain.ValidRole(role) {
		return nil, fmt.Errorf("%w: неверная роль: %s", domain.ErrInvalidInput, role)
	}

	u := &domain.User{
		Username: username,
		Role:     role,
	}
	if err := uc.repo.Create(ctx, u); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: имя пользователя уже занято", domain.ErrAlreadyExists)
		}
		return nil, err
	}
	return u, nil
}

func (uc *UserUsecase) ListUsers(ctx context.Context) ([]domain.User, error) {
	return uc.repo.List(ctx)
}

func (uc *UserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UserUsecase) UpdateRole(ctx context.Context, callerRole string, userID string, role domain.Role) error {
	if callerRole != string(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	if !domain.ValidRole(role) {
		return fmt.Errorf("%w: неверная роль: %s", domain.ErrInvalidInput, role)
	}
	return uc.repo.UpdateRole(ctx, userID, role)
}
