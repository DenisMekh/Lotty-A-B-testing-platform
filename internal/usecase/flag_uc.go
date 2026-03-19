package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type FlagUsecase struct {
	repo    repository.FlagRepository
	expRepo repository.ExperimentRepository
}

func NewFlagUsecase(repo repository.FlagRepository, expRepo repository.ExperimentRepository) *FlagUsecase {
	return &FlagUsecase{repo: repo, expRepo: expRepo}
}

func (uc *FlagUsecase) CreateFlag(ctx context.Context, flag *domain.FeatureFlag) error {
	if err := flag.Validate(); err != nil {
		return fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
	}

	if err := uc.repo.Create(ctx, flag); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return fmt.Errorf("%w: ключ уже существует", domain.ErrAlreadyExists)
		}
		return err
	}
	return nil
}

func (uc *FlagUsecase) GetFlag(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	return uc.repo.GetByKey(ctx, key)
}

func (uc *FlagUsecase) ListFlags(ctx context.Context) ([]domain.FeatureFlag, error) {
	return uc.repo.List(ctx)
}

func (uc *FlagUsecase) UpdateDefault(ctx context.Context, key string, defaultValue interface{}) error {
	flag, err := uc.repo.GetByKey(ctx, key)
	if err != nil {
		return err
	}

	if err := domain.ValidateValueType(flag.ValueType, defaultValue); err != nil {
		return fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
	}

	return uc.repo.UpdateDefault(ctx, key, defaultValue)
}

func (uc *FlagUsecase) Delete(ctx context.Context, key string) error {
	used, err := uc.expRepo.HasRunningOrPausedOnFlag(ctx, key, "")
	if err != nil {
		return err
	}
	if used {
		return fmt.Errorf("%w: невозможно удалить флаг: есть активные эксперименты", domain.ErrInvalidInput)
	}
	return uc.repo.Delete(ctx, key)
}

func (uc *FlagUsecase) Update(ctx context.Context, key string, description *string, valueType *string, defaultValue interface{}) (*domain.FeatureFlag, error) {
	flag, err := uc.repo.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	used, err := uc.expRepo.HasRunningOrPausedOnFlag(ctx, key, "")
	if err != nil {
		return nil, err
	}
	if description != nil {
		flag.Description = *description
	}
	if valueType != nil {
		vt := domain.ValueType(*valueType)
		if !domain.ValidValueType(vt) {
			return nil, fmt.Errorf("%w: неверный тип значения: %s", domain.ErrInvalidInput, *valueType)
		}
		if used && vt != flag.ValueType {
			return nil, fmt.Errorf("%w: нельзя изменить тип значения флага при активных экспериментах", domain.ErrInvalidInput)
		}
		flag.ValueType = vt
	}
	if defaultValue != nil {
		if err := domain.ValidateValueType(flag.ValueType, defaultValue); err != nil {
			return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
		}
		flag.DefaultValue = defaultValue
	}
	if flag.ValueType != "" && flag.DefaultValue != nil {
		if err := domain.ValidateValueType(flag.ValueType, flag.DefaultValue); err != nil {
			return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
		}
	}
	if err := uc.repo.Update(ctx, flag); err != nil {
		return nil, err
	}
	return flag, nil
}
