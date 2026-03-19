package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestStart_ReturnsError_WhenNotYetApproved(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Start(context.Background(), "exp-1", "owner-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "одобренные")
}

func TestStart_ReturnsError_WhenInvalidStatusTransition(t *testing.T) {
	cases := []struct {
		name     string
		status   domain.ExperimentStatus
		action   string
		callFunc func(uc *ExperimentLifecycleUseCase, ctx context.Context) error
	}{
		{
			name:   "draft to completed",
			status: domain.StatusDraft,
			callFunc: func(uc *ExperimentLifecycleUseCase, ctx context.Context) error {
				return uc.Complete(ctx, "exp-1", "u1", domain.ConclusionNoEffect, "comment", nil)
			},
		},
		{
			name:   "draft cannot start",
			status: domain.StatusDraft,
			callFunc: func(uc *ExperimentLifecycleUseCase, ctx context.Context) error {
				return uc.Start(ctx, "exp-1", "owner-1")
			},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: tt.status, OwnerID: "owner-1"}
			expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
			uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})
			err := tt.callFunc(uc, context.Background())
			assert.Error(t, err)
		})
	}
}

func TestReopen_ReturnsError_WhenNotRejected(t *testing.T) {
	cases := []struct {
		status domain.ExperimentStatus
	}{
		{domain.StatusDraft},
		{domain.StatusRunning},
		{domain.StatusCompleted},
	}
	for _, c := range cases {
		t.Run(string(c.status), func(t *testing.T) {
			exp := &domain.Experiment{ID: "exp-1", Status: c.status, OwnerID: "owner-1"}
			expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
			uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})
			err := uc.Reopen(context.Background(), "exp-1", "owner-1")
			assert.Error(t, err)
		})
	}
}

func TestReopen_Succeeds_WhenRejectedAndOwner(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusRejected, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockReviewRepo{deleteErr: nil}
	uc := NewExperimentLifecycleUseCase(expRepo, reviewRepo, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Reopen(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDraft, exp.Status)
}

func TestReopen_Succeeds_WhenRejectedAndAdmin(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusRejected, OwnerID: "other"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockReviewRepo{}
	userRepo := &mockUserRepo{users: map[string]*domain.User{"admin-1": {ID: "admin-1", Role: domain.RoleAdmin}}}
	uc := NewExperimentLifecycleUseCase(expRepo, reviewRepo, &mockApproverRepo{}, userRepo, &mockAuditRepo{})

	err := uc.Reopen(context.Background(), "exp-1", "admin-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusDraft, exp.Status)
}

func TestReopen_ReturnsForbidden_WhenNotOwnerNorAdmin(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusRejected, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	userRepo := &mockUserRepo{users: map[string]*domain.User{"viewer-1": {ID: "viewer-1", Role: domain.RoleViewer}}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, userRepo, &mockAuditRepo{})

	err := uc.Reopen(context.Background(), "exp-1", "viewer-1")
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestSubmitForReview_VariantWeights_SumCorrect(t *testing.T) {
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants: []domain.Variant{
			{ID: "v1", Key: "c", Value: "a", Weight: 50, IsControl: true},
			{ID: "v2", Key: "t", Value: "b", Weight: 50, IsControl: false},
		},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.SubmitForReview(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
}

func TestSubmitForReview_VariantWeights_NoControl(t *testing.T) {
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants: []domain.Variant{
			{ID: "v1", Key: "a", Value: "a", Weight: 50, IsControl: false},
			{ID: "v2", Key: "b", Value: "b", Weight: 50, IsControl: false},
		},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.SubmitForReview(context.Background(), "exp-1", "owner-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "контроль")
}

func TestSubmitForReview_VariantWeights_MultipleControls(t *testing.T) {
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants: []domain.Variant{
			{ID: "v1", Key: "a", Value: "a", Weight: 50, IsControl: true},
			{ID: "v2", Key: "b", Value: "b", Weight: 50, IsControl: true},
		},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.SubmitForReview(context.Background(), "exp-1", "owner-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "контроль")
}

func TestSubmitForReview_ReturnsForbidden_WhenNotOwnerNorAdmin(t *testing.T) {
	exp := &domain.Experiment{
		ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1",
		AudiencePercentage: 100,
		Variants:           []domain.Variant{{ID: "v1", Value: "a", Weight: 100, IsControl: true}},
	}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	userRepo := &mockUserRepo{users: map[string]*domain.User{"viewer-1": {ID: "viewer-1", Role: domain.RoleViewer}}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, userRepo, &mockAuditRepo{})

	err := uc.SubmitForReview(context.Background(), "exp-1", "viewer-1")
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestReview_Approved_TransitionsToApproved(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockReviewRepo{approvedCount: map[string]int{"exp-1": 1}}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"owner-1": {MinApprovals: 1, ApproverIDs: []string{"apr-1"}}}}
	userRepo := &mockUserRepo{users: map[string]*domain.User{"apr-1": {ID: "apr-1", Role: domain.RoleApprover}}}
	uc := NewExperimentLifecycleUseCase(expRepo, reviewRepo, approverRepo, userRepo, &mockAuditRepo{})

	err := uc.Review(context.Background(), "exp-1", "apr-1", domain.ReviewApproved, "ok")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusApproved, exp.Status)
}

func TestReview_Rejected_TransitionsToRejected(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	approverRepo := &mockApproverRepo{group: map[string]*domain.ApproverGroup{"owner-1": {MinApprovals: 1, ApproverIDs: []string{"apr-1"}}}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, approverRepo, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Review(context.Background(), "exp-1", "apr-1", domain.ReviewRejected, "nope")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRejected, exp.Status)
}

func TestReview_InvalidDecision(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Review(context.Background(), "exp-1", "apr-1", domain.ReviewDecision("invalid"), "")
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestReview_OwnerCannotReviewOwn(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", Status: domain.StatusInReview, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Review(context.Background(), "exp-1", "owner-1", domain.ReviewApproved, "")
	assert.True(t, errors.Is(err, domain.ErrInvalidInput))
}

func TestPause_Success(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusRunning, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Pause(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusPaused, exp.Status)
}

func TestPause_NotRunning(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusDraft, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Pause(context.Background(), "exp-1", "owner-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "неверный статус")
}

func TestResume_Success(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusPaused, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Resume(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRunning, exp.Status)
}

func TestStart_Success(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusApproved, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	reviewRepo := &mockReviewRepo{approvedCount: map[string]int{"exp-1": 1}}
	uc := NewExperimentLifecycleUseCase(expRepo, reviewRepo, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Start(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRunning, exp.Status)
	assert.NotNil(t, exp.StartedAt)
}

func TestStart_ActiveExperimentOnFlag(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusApproved, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{"exp-1": exp},
		hasRunning:  func(flagKey, excludeID string) bool { return flagKey == "fl" },
	}
	reviewRepo := &mockReviewRepo{approvedCount: map[string]int{"exp-1": 1}}
	uc := NewExperimentLifecycleUseCase(expRepo, reviewRepo, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Start(context.Background(), "exp-1", "owner-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "запущен другой")
}

func TestComplete_Success(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusRunning, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Complete(context.Background(), "exp-1", "owner-1", domain.ConclusionNoEffect, "no effect", nil)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCompleted, exp.Status)
}

func TestComplete_NoComment(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusRunning, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Complete(context.Background(), "exp-1", "owner-1", domain.ConclusionNoEffect, "", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "комментарий")
}

func TestComplete_WithConclusionType(t *testing.T) {
	winnerID := "v1"
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusRunning, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Complete(context.Background(), "exp-1", "owner-1", domain.ConclusionRolloutWinner, "winner chosen", &winnerID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCompleted, exp.Status)
	assert.Equal(t, domain.ConclusionRolloutWinner, *exp.ConclusionType)
	assert.Equal(t, "v1", *exp.WinnerVariantID)
}

func TestArchive_Success(t *testing.T) {
	exp := &domain.Experiment{ID: "exp-1", FlagKey: "fl", Status: domain.StatusCompleted, OwnerID: "owner-1"}
	expRepo := &mockExpRepo{experiments: map[string]*domain.Experiment{"exp-1": exp}}
	uc := NewExperimentLifecycleUseCase(expRepo, &mockReviewRepo{}, &mockApproverRepo{}, &mockUserRepo{}, &mockAuditRepo{})

	err := uc.Archive(context.Background(), "exp-1", "owner-1")
	require.NoError(t, err)
	assert.Equal(t, domain.StatusArchived, exp.Status)
}
