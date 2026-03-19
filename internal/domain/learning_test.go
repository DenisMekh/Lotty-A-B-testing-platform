package domain

import (
	"strings"
	"testing"
)

func TestLearningValidate_Valid(t *testing.T) {
	l := &Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "Гипотеза",
		PrimaryMetric: "conversion_rate",
		Result:        LearningResultRollout,
		ResultComment: "Успешный rollout",
		Notes:         "Инсайты",
	}
	if err := l.Validate(); err != nil {
		t.Errorf("expected valid, got %v", err)
	}
}

func TestLearningValidate_MissingExperimentID(t *testing.T) {
	l := &Learning{
		Hypothesis:    "H",
		PrimaryMetric: "m",
		Result:        LearningResultRollout,
		ResultComment: "C",
		Notes:         "N",
	}
	err := l.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "эксперимента обязателен") {
		t.Errorf("expected experiment_id error, got %v", err)
	}
}

func TestLearningValidate_MissingHypothesis(t *testing.T) {
	l := &Learning{
		ExperimentID:  "exp-1",
		PrimaryMetric: "m",
		Result:        LearningResultRollout,
		ResultComment: "C",
		Notes:         "N",
	}
	err := l.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "гипотеза обязательна") {
		t.Errorf("expected hypothesis error, got %v", err)
	}
}

func TestLearningValidate_InvalidResult(t *testing.T) {
	l := &Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "H",
		PrimaryMetric: "m",
		Result:        LearningResult("unknown"),
		ResultComment: "C",
		Notes:         "N",
	}
	err := l.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "результат должен быть") {
		t.Errorf("expected result error, got %v", err)
	}
}

func TestLearningValidate_MissingResultComment(t *testing.T) {
	l := &Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "H",
		PrimaryMetric: "m",
		Result:        LearningResultRollout,
		Notes:         "N",
	}
	err := l.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "комментарий к результату") {
		t.Errorf("expected result_comment error, got %v", err)
	}
}

func TestLearningValidate_MissingNotes(t *testing.T) {
	l := &Learning{
		ExperimentID:  "exp-1",
		Hypothesis:    "H",
		PrimaryMetric: "m",
		Result:        LearningResultRollout,
		ResultComment: "C",
	}
	err := l.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "инсайты обязательны") {
		t.Errorf("expected notes error, got %v", err)
	}
}

func TestLearningValidate_AllResults(t *testing.T) {
	results := []LearningResult{LearningResultRollout, LearningResultRollback, LearningResultNoEffect}
	for _, r := range results {
		l := &Learning{
			ExperimentID:  "exp-1",
			Hypothesis:    "H",
			PrimaryMetric: "m",
			Result:        r,
			ResultComment: "C",
			Notes:         "N",
		}
		if err := l.Validate(); err != nil {
			t.Errorf("result %s should be valid: %v", r, err)
		}
	}
}
