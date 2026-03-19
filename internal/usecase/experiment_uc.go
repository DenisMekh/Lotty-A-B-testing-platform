package usecase

import (
	"context"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type ExperimentUsecase struct {
	repo     repository.ExperimentRepository
	flagRepo repository.FlagRepository
}

func NewExperimentUsecase(repo repository.ExperimentRepository, flagRepo repository.FlagRepository) *ExperimentUsecase {
	return &ExperimentUsecase{repo: repo, flagRepo: flagRepo}
}

func (uc *ExperimentUsecase) Create(ctx context.Context, callerRole string, exp *domain.Experiment) error {
	if callerRole != string(domain.RoleAdmin) && callerRole != string(domain.RoleExperimenter) {
		return domain.ErrForbidden
	}
	if exp.Status == "" {
		exp.Status = domain.StatusDraft
	}
	if err := exp.Validate(); err != nil {
		return fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
	}
	if len(exp.Variants) == 0 {
		return fmt.Errorf("%w: требуется хотя бы один вариант", domain.ErrInvalidInput)
	}
	flag, err := uc.flagRepo.GetByKey(ctx, exp.FlagKey)
	if err != nil {
		return err
	}
	// Валидация типов значений вариантов на соответствие value_type флага
	for _, v := range exp.Variants {
		if err := domain.ValidateValueType(flag.ValueType, v.Value); err != nil {
			return fmt.Errorf("%w: вариант %q: значение не соответствует типу флага %s — %s", domain.ErrInvalidInput, v.Key, flag.ValueType, err.Error())
		}
	}
	return uc.repo.Create(ctx, exp)
}

func (uc *ExperimentUsecase) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *ExperimentUsecase) List(ctx context.Context) ([]domain.Experiment, error) {
	return uc.repo.List(ctx)
}

func (uc *ExperimentUsecase) Update(ctx context.Context, callerRole, callerID string, exp *domain.Experiment) error {
	if callerRole != string(domain.RoleAdmin) && callerRole != string(domain.RoleExperimenter) {
		return domain.ErrForbidden
	}
	existing, err := uc.repo.GetByID(ctx, exp.ID)
	if err != nil {
		return err
	}
	if existing.Status != domain.StatusDraft {
		return fmt.Errorf("%w: конфигурация заморожена, редактирование доступно только в статусе draft", domain.ErrInvalidInput)
	}
	if !existing.Status.ValidTransition(exp.Status) && exp.Status != existing.Status {
		return fmt.Errorf("%w: недопустимый переход статусов", domain.ErrInvalidInput)
	}

	exp.ConfigVersion = existing.ConfigVersion + 1

	// Снапшот текущей конфигурации перед обновлением
	snapshot := map[string]interface{}{
		"name":                existing.Name,
		"audience_percentage": existing.AudiencePercentage,
		"targeting_rules":     existing.TargetingRules,
		"description":         existing.Description,
		"hypothesis":          existing.Hypothesis,
		"variants":            existing.Variants,
	}
	if err := uc.repo.SaveVersion(ctx, exp.ID, existing.ConfigVersion, snapshot, callerID); err != nil {
		return err
	}

	if len(exp.Variants) > 0 {
		flag, err := uc.flagRepo.GetByKey(ctx, exp.FlagKey)
		if err != nil {
			return err
		}
		for _, v := range exp.Variants {
			if err := domain.ValidateValueType(flag.ValueType, v.Value); err != nil {
				return fmt.Errorf("%w: вариант %q: значение не соответствует типу флага %s — %s", domain.ErrInvalidInput, v.Key, flag.ValueType, err.Error())
			}
		}
	}

	return uc.repo.Update(ctx, exp)
}
