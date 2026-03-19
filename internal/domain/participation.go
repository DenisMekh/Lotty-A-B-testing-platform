package domain

import "time"

type ParticipationPolicy struct {
	MaxActiveExperiments int `json:"max_active_experiments"`
	CooldownHours        int `json:"cooldown_hours"`
}

type DecisionRecord struct {
	ID            string    `json:"id"`
	SubjectID     string    `json:"subject_id"`
	FlagKey       string    `json:"flag_key"`
	ExperimentID  *string   `json:"experiment_id,omitempty"`
	VariantID     *string   `json:"variant_id,omitempty"`
	ConfigVersion int       `json:"config_version"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}
