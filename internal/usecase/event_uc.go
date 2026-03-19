package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/metrics"
	"github.com/lotty-org/lotty/internal/repository"
)

type EventUsecase struct {
	eventTypeRepo repository.EventTypeRepository
	eventRepo     repository.EventRepository
}

func NewEventUsecase(eventTypeRepo repository.EventTypeRepository, eventRepo repository.EventRepository) *EventUsecase {
	return &EventUsecase{
		eventTypeRepo: eventTypeRepo,
		eventRepo:     eventRepo,
	}
}

func (uc *EventUsecase) ProcessEventBatch(ctx context.Context, req domain.EventBatchRequest) (*domain.EventBatchResult, error) {
	result := &domain.EventBatchResult{Invalid: make([]domain.InvalidEventResult, 0)}
	processedDecisions := make(map[string]bool)

	for i := range req.Events {
		ev := &req.Events[i]
		if err := ev.Validate(); err != nil {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: err.Error()})
			continue
		}

		et, err := uc.eventTypeRepo.GetByName(ctx, ev.EventType)
		if err != nil {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: "ошибка при получении типа события"})
			continue
		}
		if et == nil {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: fmt.Sprintf("тип события %q не найден", ev.EventType)})
			continue
		}

		if err := et.ValidateEventProperties(ev.Properties); err != nil {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: err.Error()})
			continue
		}

		exists, err := uc.eventRepo.DecisionExists(ctx, ev.DecisionID)
		if err != nil {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: "ошибка при проверке решения"})
			continue
		}
		if !exists {
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: "decision_id не найден"})
			continue
		}

		status := domain.AttributionPending
		if et.IsExposure {
			status = domain.AttributionAttributed
		} else if et.RequiresExposure {
			hasExposure, err := uc.eventRepo.HasExposureForDecision(ctx, ev.DecisionID)
			if err != nil {
				result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: "ошибка при проверке экспозиции"})
				continue
			}
			if hasExposure {
				status = domain.AttributionAttributed
			}
		}

		e := &domain.Event{
			ID:                ev.ID,
			EventType:         ev.EventType,
			DecisionID:        ev.DecisionID,
			SubjectID:         ev.SubjectID,
			Properties:        ev.Properties,
			EventTimestamp:    ev.EventTimestamp,
			AttributionStatus: status,
		}
		if err := uc.eventRepo.Save(ctx, e); err != nil {
			if errors.Is(err, domain.ErrDuplicateEvent) {
				result.Duplicates++
				continue
			}
			result.Invalid = append(result.Invalid, domain.InvalidEventResult{EventID: ev.ID, Error: err.Error()})
			continue
		}
		result.Processed++

		if et.IsExposure && !processedDecisions[ev.DecisionID] {
			if err := uc.eventRepo.MarkAttributed(ctx, ev.DecisionID); err != nil {
				continue
			}
			processedDecisions[ev.DecisionID] = true
		}
	}

	result.Rejected = len(result.Invalid)
	if result.Processed > 0 {
		metrics.EventsProcessedTotal.Add(float64(result.Processed))
	}
	return result, nil
}
