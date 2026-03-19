package domain

import (
	"fmt"
	"time"
)

type LearningResult string

const (
	LearningResultRollout  LearningResult = "rollout"
	LearningResultRollback LearningResult = "rollback"
	LearningResultNoEffect LearningResult = "no_effect"
)

type Learning struct {
	ID               string         `json:"id"`
	ExperimentID     string         `json:"experiment_id"`
	ExperimentName   string         `json:"experiment_name"`
	FlagKey          string         `json:"flag_key"`
	Hypothesis       string         `json:"hypothesis"`
	PrimaryMetric    string         `json:"primary_metric"`
	GuardrailsUsed   []string       `json:"guardrails_used"`
	Result           LearningResult `json:"result"`
	ResultComment    string         `json:"result_comment"`
	WinnerVariant    string         `json:"winner_variant,omitempty"`
	TargetingSummary string         `json:"targeting_summary,omitempty"`
	Tags             []string       `json:"tags"`
	Notes            string         `json:"notes"`
	ReportLink       string         `json:"report_link,omitempty"`
	TicketLink       string         `json:"ticket_link,omitempty"`
	CreatedBy        string         `json:"created_by"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

func (l *Learning) Validate() error {
	if l.ExperimentID == "" {
		return fmt.Errorf("идентификатор эксперимента обязателен")
	}
	if l.Hypothesis == "" {
		return fmt.Errorf("гипотеза обязательна")
	}
	if l.PrimaryMetric == "" {
		return fmt.Errorf("основная метрика обязательна")
	}
	if l.Result == "" {
		return fmt.Errorf("результат обязателен")
	}
	if l.Result != LearningResultRollout && l.Result != LearningResultRollback && l.Result != LearningResultNoEffect {
		return fmt.Errorf("результат должен быть rollout, rollback или no_effect")
	}
	if l.ResultComment == "" {
		return fmt.Errorf("комментарий к результату обязателен")
	}
	if l.Notes == "" {
		return fmt.Errorf("краткие инсайты обязательны")
	}
	return nil
}

type LearningFilter struct {
	Query         string // полнотекстовый поиск
	FlagKey       string
	OwnerID       string
	Result        string
	Tag           string
	PrimaryMetric string
	DateFrom      *time.Time
	DateTo        *time.Time
}

type SimilarLearningMatch struct {
	Learning     Learning `json:"learning"`
	MatchScore   float64  `json:"match_score"`
	MatchReasons []string `json:"match_reasons"`
}
