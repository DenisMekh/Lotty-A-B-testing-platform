package usecase

import (
	"context"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type ApproverGroupUsecase struct {
	repo     repository.ApproverGroupRepository
	userRepo repository.UserRepository
}

func NewApproverGroupUsecase(repo repository.ApproverGroupRepository, userRepo repository.UserRepository) *ApproverGroupUsecase {
	return &ApproverGroupUsecase{repo: repo, userRepo: userRepo}
}

func (uc *ApproverGroupUsecase) Create(ctx context.Context, callerRole string, g *domain.ApproverGroup) error {
	if callerRole != string(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	if g.MinApprovals < 1 {
		return fmt.Errorf("%w: минимальное число одобрений должно быть не менее 1", domain.ErrInvalidInput)
	}
	_, err := uc.userRepo.GetByID(ctx, g.ExperimenterID)
	if err != nil {
		return err
	}
	existing, _ := uc.repo.GetByExperimenterID(ctx, g.ExperimenterID)
	if existing != nil {
		return fmt.Errorf("%w: группа апруверов уже существует для этого экспериментатора", domain.ErrAlreadyExists)
	}
	return uc.repo.Create(ctx, g)
}

func (uc *ApproverGroupUsecase) GetByExperimenterID(ctx context.Context, experimenterID, callerID string) (*domain.ApproverGroup, error) {
	if callerID == "" {
		return nil, domain.ErrForbidden
	}
	if callerID != experimenterID {
		caller, err := uc.userRepo.GetByID(ctx, callerID)
		if err != nil {
			return nil, err
		}
		if caller.Role != domain.RoleAdmin {
			return nil, domain.ErrForbidden
		}
	}
	return uc.repo.GetByExperimenterID(ctx, experimenterID)
}

func (uc *ApproverGroupUsecase) Update(ctx context.Context, callerRole string, experimenterID string, minApprovals int, approverIDs []string) error {
	if callerRole != string(domain.RoleAdmin) {
		return domain.ErrForbidden
	}
	if minApprovals < 1 {
		return fmt.Errorf("%w: минимальное число одобрений должно быть не менее 1", domain.ErrInvalidInput)
	}
	existing, err := uc.repo.GetByExperimenterID(ctx, experimenterID)
	if err != nil {
		return err
	}
	if existing == nil {
		return domain.ErrNotFound
	}
	existing.MinApprovals = minApprovals
	existing.ApproverIDs = approverIDs
	return uc.repo.Update(ctx, existing)
}
