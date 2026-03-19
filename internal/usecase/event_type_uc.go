package usecase

import (
	"context"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

type EventTypeUsecase struct {
	repo repository.EventTypeRepository
}

func NewEventTypeUsecase(repo repository.EventTypeRepository) *EventTypeUsecase {
	return &EventTypeUsecase{repo: repo}
}

func (uc *EventTypeUsecase) Create(ctx context.Context, et *domain.EventType) error {
	if et.Name == "" {
		return fmt.Errorf("название обязательно")
	}
	if et.RequiredFields == nil {
		et.RequiredFields = []string{}
	}
	if et.FieldValidations == nil {
		et.FieldValidations = make(map[string]domain.FieldValidation)
	}
	return uc.repo.Create(ctx, et)
}

func (uc *EventTypeUsecase) List(ctx context.Context) ([]domain.EventType, error) {
	return uc.repo.List(ctx)
}
