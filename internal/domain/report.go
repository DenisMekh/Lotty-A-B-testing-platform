package domain

import "time"

type ReportPeriod struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type MetricResult struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

type VariantReport struct {
	VariantID    string         `json:"variant_id"`
	VariantName  string         `json:"variant_name"`
	IsControl    bool           `json:"is_control"`
	SubjectCount int            `json:"subject_count"`
	Metrics      []MetricResult `json:"metrics"`
}

type ExperimentReport struct {
	ExperimentID   string          `json:"experiment_id"`
	ExperimentName string          `json:"experiment_name"`
	Period         ReportPeriod    `json:"period"`
	Variants       []VariantReport `json:"variants"`
}
