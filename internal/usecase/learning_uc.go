package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type LearningUsecase struct {
	learningRepo repository.LearningRepository
	expRepo      repository.ExperimentRepository
	auditRepo    repository.AuditLogRepository
}

func NewLearningUsecase(
	lr repository.LearningRepository,
	er repository.ExperimentRepository,
	ar repository.AuditLogRepository,
) *LearningUsecase {
	return &LearningUsecase{
		learningRepo: lr,
		expRepo:      er,
		auditRepo:    ar,
	}
}

func (uc *LearningUsecase) Create(ctx context.Context, callerID, callerRole string, l *domain.Learning) error {
	if err := l.Validate(); err != nil {
		return err
	}

	exp, err := uc.expRepo.GetByID(ctx, l.ExperimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusCompleted && exp.Status != domain.StatusArchived {
		return fmt.Errorf("%w: эксперимент должен быть завершён или архивирован", domain.ErrInvalidInput)
	}

	_, err = uc.learningRepo.GetByExperimentID(ctx, l.ExperimentID)
	if err == nil {
		return domain.ErrAlreadyExists
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}

	l.ExperimentName = exp.Name
	l.FlagKey = exp.FlagKey
	l.CreatedBy = callerID

	if err := uc.learningRepo.Create(ctx, l); err != nil {
		return err
	}

	_ = uc.auditRepo.Create(ctx, &domain.AuditEntry{
		EntityType: "learning",
		EntityID:   l.ID,
		Action:     "create",
		ActorID:    &callerID,
		Details:    map[string]interface{}{"experiment_id": l.ExperimentID, "result": string(l.Result)},
	})

	return nil
}

func (uc *LearningUsecase) Update(ctx context.Context, callerID, callerRole string, l *domain.Learning) error {
	existing, err := uc.learningRepo.GetByID(ctx, l.ID)
	if err != nil {
		return err
	}

	if callerRole != string(domain.RoleAdmin) && existing.CreatedBy != callerID {
		return domain.ErrForbidden
	}

	if err := l.Validate(); err != nil {
		return err
	}

	l.ExperimentID = existing.ExperimentID
	l.CreatedBy = existing.CreatedBy
	l.CreatedAt = existing.CreatedAt
	l.ExperimentName = existing.ExperimentName
	l.FlagKey = existing.FlagKey

	if err := uc.learningRepo.Update(ctx, l); err != nil {
		return err
	}

	_ = uc.auditRepo.Create(ctx, &domain.AuditEntry{
		EntityType: "learning",
		EntityID:   l.ID,
		Action:     "update",
		ActorID:    &callerID,
		Details:    map[string]interface{}{"updated_fields": "hypothesis,result,notes,etc"},
	})

	return nil
}

func (uc *LearningUsecase) GetByID(ctx context.Context, id string) (*domain.Learning, error) {
	return uc.learningRepo.GetByID(ctx, id)
}

func (uc *LearningUsecase) GetByExperimentID(ctx context.Context, experimentID string) (*domain.Learning, error) {
	return uc.learningRepo.GetByExperimentID(ctx, experimentID)
}

func (uc *LearningUsecase) Search(ctx context.Context, filter domain.LearningFilter) ([]domain.Learning, error) {
	return uc.learningRepo.Search(ctx, filter)
}

func (uc *LearningUsecase) Delete(ctx context.Context, id string) error {
	return uc.learningRepo.Delete(ctx, id)
}

func (uc *LearningUsecase) FindSimilar(ctx context.Context, experimentID string, limit int) ([]domain.SimilarLearningMatch, error) {
	if limit <= 0 {
		limit = 5
	}
	return uc.learningRepo.FindSimilar(ctx, experimentID, limit)
}
