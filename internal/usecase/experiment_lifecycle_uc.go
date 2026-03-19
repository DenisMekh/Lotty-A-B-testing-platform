package usecase

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/repository"
)

const floatEpsilon = 1e-6

type ExperimentLifecycleUseCase struct {
	expRepo      repository.ExperimentRepository
	reviewRepo   repository.ReviewRepository
	approverRepo repository.ApproverGroupRepository
	userRepo     repository.UserRepository
	auditRepo    repository.AuditLogRepository
}

func NewExperimentLifecycleUseCase(
	expRepo repository.ExperimentRepository,
	reviewRepo repository.ReviewRepository,
	approverRepo repository.ApproverGroupRepository,
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
) *ExperimentLifecycleUseCase {
	return &ExperimentLifecycleUseCase{
		expRepo:      expRepo,
		reviewRepo:   reviewRepo,
		approverRepo: approverRepo,
		userRepo:     userRepo,
		auditRepo:    auditRepo,
	}
}

func (uc *ExperimentLifecycleUseCase) canReview(ctx context.Context, exp *domain.Experiment, reviewerID string) (minApprovals int, err error) {
	group, err := uc.approverRepo.GetByExperimenterID(ctx, exp.OwnerID)
	if err != nil {
		return 0, err
	}
	if group == nil {
		reviewer, err := uc.userRepo.GetByID(ctx, reviewerID)
		if err != nil {
			return 0, err
		}
		if reviewer.Role != domain.RoleApprover && reviewer.Role != domain.RoleAdmin {
			return 0, fmt.Errorf("%w: ревьюер должен иметь роль approver или admin", domain.ErrForbidden)
		}
		return 1, nil
	}
	for _, id := range group.ApproverIDs {
		if id == reviewerID {
			return group.MinApprovals, nil
		}
	}
	reviewer, _ := uc.userRepo.GetByID(ctx, reviewerID)
	if reviewer != nil && reviewer.Role == domain.RoleAdmin {
		return group.MinApprovals, nil
	}
	return 0, fmt.Errorf("%w: ревьюер не входит в группу апруверов", domain.ErrForbidden)
}

func (uc *ExperimentLifecycleUseCase) audit(ctx context.Context, entityType, entityID, action, actorID string, details map[string]interface{}) error {
	return uc.auditRepo.Create(ctx, &domain.AuditEntry{
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		ActorID:    &actorID,
		Details:    details,
	})
}

func (uc *ExperimentLifecycleUseCase) validateForSubmit(exp *domain.Experiment) error {
	if len(exp.Variants) == 0 {
		return fmt.Errorf("%w: требуется хотя бы один вариант", domain.ErrInvalidInput)
	}
	var sumWeight float64
	controlCount := 0
	for _, v := range exp.Variants {
		sumWeight += v.Weight
		if v.IsControl {
			controlCount++
		}
	}
	if controlCount != 1 {
		return fmt.Errorf("%w: требуется ровно один контрольный вариант", domain.ErrInvalidInput)
	}
	if math.Abs(sumWeight-exp.AudiencePercentage) > floatEpsilon {
		return fmt.Errorf("%w: сумма весов вариантов должна равняться доле аудитории (получено %.2f, требуется %.2f)", domain.ErrInvalidInput, sumWeight, exp.AudiencePercentage)
	}
	return nil
}

func (uc *ExperimentLifecycleUseCase) SubmitForReview(ctx context.Context, experimentID, actorID string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusDraft {
		return fmt.Errorf("%w: на ревью можно отправить только черновики", domain.ErrInvalidInput)
	}
	if err := uc.validateForSubmit(exp); err != nil {
		return err
	}
	if exp.OwnerID != actorID {
		user, err := uc.userRepo.GetByID(ctx, actorID)
		if err != nil {
			return err
		}
		if user.Role != domain.RoleAdmin {
			return domain.ErrForbidden
		}
	}
	exp.Status = domain.StatusInReview
	if err := uc.expRepo.Update(ctx, exp); err != nil {
		return err
	}
	return uc.audit(ctx, "experiment", experimentID, "submit_for_review", actorID, nil)
}

func (uc *ExperimentLifecycleUseCase) Review(ctx context.Context, experimentID, reviewerID string, decision domain.ReviewDecision, comment string) error {
	if !domain.ValidReviewDecision(decision) {
		return fmt.Errorf("%w: неверное решение ревью", domain.ErrInvalidInput)
	}
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusInReview {
		return fmt.Errorf("%w: эксперимент должен быть на ревью", domain.ErrInvalidInput)
	}
	if exp.OwnerID == reviewerID {
		return fmt.Errorf("%w: владелец не может ревьюить свой эксперимент", domain.ErrInvalidInput)
	}
	minApprovals, err := uc.canReview(ctx, exp, reviewerID)
	if err != nil {
		return err
	}
	rev := &domain.Review{
		ExperimentID: experimentID,
		ReviewerID:   reviewerID,
		Decision:     decision,
		Comment:      comment,
	}
	if err := uc.reviewRepo.Create(ctx, rev); err != nil {
		return err
	}
	switch decision {
	case domain.ReviewApproved:
		count, err := uc.reviewRepo.CountApprovedByExperiment(ctx, experimentID)
		if err != nil {
			return err
		}
		if count >= minApprovals {
			exp.Status = domain.StatusApproved
			if err := uc.expRepo.Update(ctx, exp); err != nil {
				return err
			}
		}
	case domain.ReviewChangesRequested:
		if err := uc.reviewRepo.DeleteByExperiment(ctx, experimentID); err != nil {
			return err
		}
		exp.Status = domain.StatusDraft
		if err := uc.expRepo.Update(ctx, exp); err != nil {
			return err
		}
	case domain.ReviewRejected:
		exp.Status = domain.StatusRejected
		if err := uc.expRepo.Update(ctx, exp); err != nil {
			return err
		}
	}
	return uc.audit(ctx, "experiment", experimentID, "review_"+string(decision), reviewerID, map[string]interface{}{
		"comment": comment,
	})
}

func (uc *ExperimentLifecycleUseCase) Start(ctx context.Context, experimentID, actorID string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusApproved {
		return fmt.Errorf("%w: запускать можно только одобренные эксперименты", domain.ErrInvalidInput)
	}

	// B3-3: дополнительная проверка — запуск блокируется, если одобрений недостаточно
	minApprovals := 1
	group, err := uc.approverRepo.GetByExperimenterID(ctx, exp.OwnerID)
	if err != nil {
		return err
	}
	if group != nil {
		minApprovals = group.MinApprovals
	}
	approvedCount, err := uc.reviewRepo.CountApprovedByExperiment(ctx, experimentID)
	if err != nil {
		return err
	}
	if approvedCount < minApprovals {
		return fmt.Errorf("%w: недостаточно одобрений (%d из %d)", domain.ErrInvalidInput, approvedCount, minApprovals)
	}

	exists, err := uc.expRepo.HasRunningOrPausedOnFlag(ctx, exp.FlagKey, experimentID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("%w: на этом флаге уже запущен другой эксперимент", domain.ErrInvalidInput)
	}
	now := time.Now()
	exp.Status = domain.StatusRunning
	exp.StartedAt = &now
	if err := uc.expRepo.Update(ctx, exp); err != nil {
		return err
	}
	return uc.audit(ctx, "experiment", experimentID, "start", actorID, nil)
}

func (uc *ExperimentLifecycleUseCase) Pause(ctx context.Context, experimentID, actorID string) error {
	return uc.transition(ctx, experimentID, actorID, domain.StatusPaused, domain.StatusRunning, "pause")
}

func (uc *ExperimentLifecycleUseCase) Resume(ctx context.Context, experimentID, actorID string) error {
	return uc.transition(ctx, experimentID, actorID, domain.StatusRunning, domain.StatusPaused, "resume")
}

func (uc *ExperimentLifecycleUseCase) transition(ctx context.Context, experimentID, actorID string, to, from domain.ExperimentStatus, action string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != from {
		return fmt.Errorf("%w: неверный статус для действия %s", domain.ErrInvalidInput, action)
	}
	exp.Status = to
	if action == "resume" {
		exp.PausedByGuardrail = false
	}
	if err := uc.expRepo.Update(ctx, exp); err != nil {
		return err
	}
	return uc.audit(ctx, "experiment", experimentID, action, actorID, nil)
}

func (uc *ExperimentLifecycleUseCase) Complete(ctx context.Context, experimentID, actorID string, conclusionType domain.ConclusionType, comment string, winnerVariantID *string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusRunning && exp.Status != domain.StatusPaused {
		return fmt.Errorf("%w: завершать можно только запущенные или приостановленные эксперименты", domain.ErrInvalidInput)
	}
	if conclusionType != domain.ConclusionRolloutWinner && conclusionType != domain.ConclusionRollback && conclusionType != domain.ConclusionNoEffect {
		return fmt.Errorf("%w: неверный тип заключения", domain.ErrInvalidInput)
	}
	if comment == "" {
		return fmt.Errorf("%w: комментарий к заключению обязателен", domain.ErrInvalidInput)
	}
	if conclusionType == domain.ConclusionRolloutWinner && (winnerVariantID == nil || *winnerVariantID == "") {
		return fmt.Errorf("%w: winner_variant_id обязателен для rollout_winner", domain.ErrInvalidInput)
	}
	now := time.Now()
	exp.Status = domain.StatusCompleted
	exp.CompletedAt = &now
	exp.ConclusionType = &conclusionType
	exp.ConclusionComment = comment
	exp.WinnerVariantID = winnerVariantID
	if err := uc.expRepo.Update(ctx, exp); err != nil {
		return err
	}
	return uc.audit(ctx, "experiment", experimentID, "complete", actorID, map[string]interface{}{
		"conclusion_type":   conclusionType,
		"winner_variant_id": winnerVariantID,
	})
}

func (uc *ExperimentLifecycleUseCase) Archive(ctx context.Context, experimentID, actorID string) error {
	return uc.transition(ctx, experimentID, actorID, domain.StatusArchived, domain.StatusCompleted, "archive")
}

func (uc *ExperimentLifecycleUseCase) Reopen(ctx context.Context, experimentID, actorID string) error {
	exp, err := uc.expRepo.GetByID(ctx, experimentID)
	if err != nil {
		return err
	}
	if exp.Status != domain.StatusRejected {
		return fmt.Errorf("%w: только отклоненные эксперименты можно вернуть в черновик", domain.ErrInvalidInput)
	}
	if exp.OwnerID != actorID {
		user, err := uc.userRepo.GetByID(ctx, actorID)
		if err != nil {
			return err
		}
		if user.Role != domain.RoleAdmin {
			return domain.ErrForbidden
		}
	}

	if err := uc.reviewRepo.DeleteByExperiment(ctx, experimentID); err != nil {
		return err
	}

	exp.Status = domain.StatusDraft
	if err := uc.expRepo.Update(ctx, exp); err != nil {
		return err
	}
	return uc.audit(ctx, "experiment", experimentID, "reopen", actorID, nil)
}
