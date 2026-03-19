package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestLearningCreate_Success(t *testing.T) {
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{
			"exp-1": {ID: "exp-1", Name: "Checkout Color", FlagKey: "checkout_btn", Status: domain.StatusCompleted},
		},
	}
	learningRepo := &mockLearningRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "Зелёная кнопка повышает конверсию",
		PrimaryMetric: "conversion_rate",
		Result:        domain.LearningResultRollout,
		ResultComment: "Конверсия выросла на 12%",
		Notes:         "Статистически значимый результат",
	}
	err := uc.Create(context.Background(), "user-1", "experimenter", l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if l.ExperimentName != "Checkout Color" {
		t.Errorf("expected experiment_name=Checkout Color, got %s", l.ExperimentName)
	}
	if l.FlagKey != "checkout_btn" {
		t.Errorf("expected flag_key=checkout_btn, got %s", l.FlagKey)
	}
	if len(auditRepo.entries) != 1 {
		t.Errorf("expected 1 audit entry, got %d", len(auditRepo.entries))
	}
}

func TestLearningCreate_ExperimentNotCompleted(t *testing.T) {
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{
			"exp-1": {ID: "exp-1", Name: "Test", FlagKey: "flag_a", Status: domain.StatusRunning},
		},
	}
	learningRepo := &mockLearningRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "Hypothesis",
		PrimaryMetric: "metric",
		Result:        domain.LearningResultRollout,
		ResultComment: "Comment",
		Notes:         "Notes",
	}
	err := uc.Create(context.Background(), "user-1", "experimenter", l)
	if err == nil {
		t.Fatal("expected error for running experiment")
	}
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
	if len(auditRepo.entries) != 0 {
		t.Errorf("expected 0 audit entries, got %d", len(auditRepo.entries))
	}
}

func TestLearningCreate_Duplicate(t *testing.T) {
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{
			"exp-1": {ID: "exp-1", Name: "Test", FlagKey: "flag_a", Status: domain.StatusCompleted},
		},
	}
	learningRepo := &mockLearningRepo{
		byExp: map[string]*domain.Learning{
			"exp-1": {ExperimentID: "exp-1"},
		},
	}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "Hypothesis",
		PrimaryMetric: "metric",
		Result:        domain.LearningResultRollout,
		ResultComment: "Comment",
		Notes:         "Notes",
	}
	err := uc.Create(context.Background(), "user-1", "experimenter", l)
	if err == nil {
		t.Fatal("expected error for duplicate learning")
	}
	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestLearningCreate_ValidationFails(t *testing.T) {
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{
			"exp-1": {ID: "exp-1", Name: "Test", FlagKey: "flag_a", Status: domain.StatusCompleted},
		},
	}
	learningRepo := &mockLearningRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "", // пустая гипотеза
		PrimaryMetric: "metric",
		Result:        domain.LearningResultRollout,
		ResultComment: "Comment",
		Notes:         "Notes",
	}
	err := uc.Create(context.Background(), "user-1", "experimenter", l)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(err, domain.ErrInvalidInput) {
		if err == nil || (err != nil && !strings.Contains(err.Error(), "гипотеза")) {
			t.Errorf("expected hypothesis validation error, got %v", err)
		}
	}
}

func TestLearningUpdate_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"learning-exp-1": {
				ID:             "learning-exp-1",
				ExperimentID:   "exp-1",
				ExperimentName: "Old Name",
				FlagKey:        "flag_a",
				Hypothesis:     "Old",
				PrimaryMetric:  "m1",
				Result:         domain.LearningResultRollout,
				ResultComment:  "Old comment",
				Notes:          "Old notes",
				CreatedBy:      "user-1",
			},
		},
		byExp: map[string]*domain.Learning{
			"exp-1": {
				ID:             "learning-exp-1",
				ExperimentID:   "exp-1",
				ExperimentName: "Old Name",
				FlagKey:        "flag_a",
				Hypothesis:     "Old",
				PrimaryMetric:  "m1",
				Result:         domain.LearningResultRollout,
				ResultComment:  "Old comment",
				Notes:          "Old notes",
				CreatedBy:      "user-1",
			},
		},
	}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ID:             "learning-exp-1",
		ExperimentID:   "exp-1",
		ExperimentName: "Old Name",
		FlagKey:        "flag_a",
		Hypothesis:     "New hypothesis",
		PrimaryMetric:  "m1",
		Result:         domain.LearningResultRollout,
		ResultComment:  "New comment",
		Notes:          "New notes",
	}
	err := uc.Update(context.Background(), "user-1", "experimenter", l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if l.ExperimentID != "exp-1" || l.CreatedBy != "user-1" {
		t.Errorf("immutable fields changed: experiment_id=%s created_by=%s", l.ExperimentID, l.CreatedBy)
	}
	if len(auditRepo.entries) != 1 {
		t.Errorf("expected 1 audit entry, got %d", len(auditRepo.entries))
	}
}

func TestLearningUpdate_Forbidden(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"learning-1": {
				ID:            "learning-1",
				ExperimentID:  "exp-1",
				CreatedBy:     "user-1",
				Hypothesis:    "H",
				PrimaryMetric: "m",
				Result:        domain.LearningResultRollout,
				ResultComment: "C",
				Notes:         "N",
			},
		},
		byExp: map[string]*domain.Learning{
			"exp-1": {
				ID:           "learning-1",
				ExperimentID: "exp-1",
				CreatedBy:    "user-1",
			},
		},
	}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ID:            "learning-1",
		ExperimentID:  "exp-1",
		Hypothesis:    "New",
		PrimaryMetric: "m",
		Result:        domain.LearningResultRollout,
		ResultComment: "C",
		Notes:         "N",
		CreatedBy:     "user-1",
	}
	err := uc.Update(context.Background(), "user-other", "experimenter", l)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestLearningUpdate_AdminAllowed(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"learning-1": {
				ID:            "learning-1",
				ExperimentID:  "exp-1",
				CreatedBy:     "owner-user",
				Hypothesis:    "H",
				PrimaryMetric: "m",
				Result:        domain.LearningResultRollout,
				ResultComment: "C",
				Notes:         "N",
			},
		},
		byExp: map[string]*domain.Learning{
			"exp-1": {
				ID:           "learning-1",
				ExperimentID: "exp-1",
				CreatedBy:    "owner-user",
			},
		},
	}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	l := &domain.Learning{
		ID:            "learning-1",
		ExperimentID:  "exp-1",
		Hypothesis:    "Admin updated",
		PrimaryMetric: "m",
		Result:        domain.LearningResultRollout,
		ResultComment: "C",
		Notes:         "N",
		CreatedBy:     "owner-user",
	}
	err := uc.Update(context.Background(), "admin-user", string(domain.RoleAdmin), l)
	if err != nil {
		t.Fatalf("admin should be able to update: %v", err)
	}
}

func TestLearningSearch(t *testing.T) {
	learningRepo := &mockLearningRepo{
		searchResult: []domain.Learning{
			{ID: "l1", ExperimentID: "exp-1", Hypothesis: "H1", Notes: "N1"},
		},
	}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	list, err := uc.Search(context.Background(), domain.LearningFilter{Query: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 result, got %d", len(list))
	}
	if list[0].ID != "l1" {
		t.Errorf("expected ID l1, got %s", list[0].ID)
	}
}

func TestLearningFindSimilar(t *testing.T) {
	learningRepo := &mockLearningRepo{
		similarResult: []domain.SimilarLearningMatch{
			{Learning: domain.Learning{ID: "l2", ExperimentID: "exp-2"}, MatchScore: 3.0, MatchReasons: []string{"same flag"}},
		},
	}
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{
			"exp-1": {ID: "exp-1", FlagKey: "flag_a"},
		},
	}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	matches, err := uc.FindSimilar(context.Background(), "exp-1", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 1 {
		t.Errorf("expected 1 match, got %d", len(matches))
	}
	if matches[0].MatchScore != 3.0 {
		t.Errorf("expected match_score 3.0, got %f", matches[0].MatchScore)
	}
}

func TestLearningDelete_Success(t *testing.T) {
	learningRepo := &mockLearningRepo{
		learnings: map[string]*domain.Learning{
			"learning-1": {
				ID:            "learning-1",
				ExperimentID:  "exp-1",
				Hypothesis:    "H",
				PrimaryMetric: "m",
				Result:        domain.LearningResultRollout,
				ResultComment: "C",
				Notes:         "N",
			},
		},
		byExp: map[string]*domain.Learning{
			"exp-1": {ID: "learning-1", ExperimentID: "exp-1"},
		},
	}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	err := uc.Delete(context.Background(), "learning-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := learningRepo.learnings["learning-1"]; ok {
		t.Error("learning should be deleted")
	}
}

func TestLearningDelete_NotFound(t *testing.T) {
	learningRepo := &mockLearningRepo{learnings: map[string]*domain.Learning{}}
	expRepo := &mockExpRepo{}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	err := uc.Delete(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent learning")
	}
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestLearningFindSimilar_ZeroLimit(t *testing.T) {
	learningRepo := &mockLearningRepo{
		similarResult: []domain.SimilarLearningMatch{
			{Learning: domain.Learning{ID: "l1"}, MatchScore: 1.0},
			{Learning: domain.Learning{ID: "l2"}, MatchScore: 2.0},
			{Learning: domain.Learning{ID: "l3"}, MatchScore: 3.0},
		},
	}
	expRepo := &mockExpRepo{
		experiments: map[string]*domain.Experiment{"exp-1": {ID: "exp-1", FlagKey: "f"}},
	}
	auditRepo := &mockAuditRepo{}
	uc := NewLearningUsecase(learningRepo, expRepo, auditRepo)

	matches, err := uc.FindSimilar(context.Background(), "exp-1", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 3 {
		t.Errorf("expected 3 matches (limit 0 uses default 5), got %d", len(matches))
	}
}
