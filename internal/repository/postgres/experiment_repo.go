package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type ExperimentRepo struct {
	pool *pgxpool.Pool
}

func NewExperimentRepo(pool *pgxpool.Pool) *ExperimentRepo {
	return &ExperimentRepo{pool: pool}
}

func (r *ExperimentRepo) Create(ctx context.Context, exp *domain.Experiment) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	targetingJSON, _ := json.Marshal(exp.TargetingRules)
	conflictPolicy := string(exp.ConflictPolicy)
	if conflictPolicy == "" {
		conflictPolicy = "mutual_exclusion"
	}

	const q = `
		INSERT INTO experiments (name, flag_key, status, owner_id, audience_percentage, targeting_rules, config_version, description, hypothesis, conflict_domains, conflict_policy, priority, bid)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at, updated_at`
	err = tx.QueryRow(ctx, q,
		exp.Name, exp.FlagKey, exp.Status, exp.OwnerID, exp.AudiencePercentage,
		targetingJSON, exp.ConfigVersion, exp.Description, exp.Hypothesis,
		exp.ConflictDomains, conflictPolicy, exp.Priority, exp.Bid).
		Scan(&exp.ID, &exp.CreatedAt, &exp.UpdatedAt)
	if err != nil {
		return err
	}

	for i := range exp.Variants {
		exp.Variants[i].ExperimentID = exp.ID
		valJSON, err := json.Marshal(exp.Variants[i].Value)
		if err != nil {
			return err
		}
		const vq = `
			INSERT INTO experiment_variants (experiment_id, key, value, weight, is_control)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, created_at`
		if err := tx.QueryRow(ctx, vq,
			exp.Variants[i].ExperimentID, exp.Variants[i].Key, valJSON,
			exp.Variants[i].Weight, exp.Variants[i].IsControl).
			Scan(&exp.Variants[i].ID, &exp.Variants[i].CreatedAt); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *ExperimentRepo) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	const q = `
		SELECT id, name, flag_key, status, owner_id, audience_percentage, targeting_rules::text,
			config_version, description, hypothesis, conclusion_type, conclusion_comment, winner_variant_id,
			COALESCE(guardrail_rollback, false), COALESCE(paused_by_guardrail, false),
			conflict_domains, COALESCE(conflict_policy, 'mutual_exclusion'), COALESCE(priority, 0), COALESCE(bid, 0),
			created_at, updated_at, started_at, completed_at
		FROM experiments WHERE id = $1`
	var exp domain.Experiment
	var targetingRaw, winnerVariantID, conclusionTypeRaw, descriptionRaw, hypothesisRaw, conclusionCommentRaw *string
	var conflictPolicyRaw string
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&exp.ID, &exp.Name, &exp.FlagKey, &exp.Status, &exp.OwnerID, &exp.AudiencePercentage,
		&targetingRaw, &exp.ConfigVersion, &descriptionRaw, &hypothesisRaw,
		&conclusionTypeRaw, &conclusionCommentRaw, &winnerVariantID,
		&exp.GuardrailRollback, &exp.PausedByGuardrail,
		&exp.ConflictDomains, &conflictPolicyRaw, &exp.Priority, &exp.Bid,
		&exp.CreatedAt, &exp.UpdatedAt, &exp.StartedAt, &exp.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if targetingRaw != nil && *targetingRaw != "" {
		var tr domain.TargetingRule
		if err := json.Unmarshal([]byte(*targetingRaw), &tr); err == nil {
			exp.TargetingRules = &tr
		}
	}
	if winnerVariantID != nil {
		exp.WinnerVariantID = winnerVariantID
	}
	if descriptionRaw != nil {
		exp.Description = *descriptionRaw
	}
	if hypothesisRaw != nil {
		exp.Hypothesis = *hypothesisRaw
	}
	if conclusionTypeRaw != nil && *conclusionTypeRaw != "" {
		ct := domain.ConclusionType(*conclusionTypeRaw)
		exp.ConclusionType = &ct
	}
	if conclusionCommentRaw != nil {
		exp.ConclusionComment = *conclusionCommentRaw
	}
	if conflictPolicyRaw != "" {
		exp.ConflictPolicy = domain.ConflictPolicy(conflictPolicyRaw)
	} else {
		exp.ConflictPolicy = domain.PolicyMutualExclusion
	}
	variants, err := r.getVariants(ctx, id)
	if err != nil {
		return nil, err
	}
	exp.Variants = variants
	return &exp, nil
}

func (r *ExperimentRepo) getVariants(ctx context.Context, experimentID string) ([]domain.Variant, error) {
	const q = `SELECT id, experiment_id, key, value::text, weight, is_control, created_at FROM experiment_variants WHERE experiment_id = $1 ORDER BY created_at`
	rows, err := r.pool.Query(ctx, q, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	variants := make([]domain.Variant, 0)
	for rows.Next() {
		var v domain.Variant
		var valRaw string
		if err := rows.Scan(&v.ID, &v.ExperimentID, &v.Key, &valRaw, &v.Weight, &v.IsControl, &v.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(valRaw), &v.Value); err != nil {
			return nil, err
		}
		variants = append(variants, v)
	}
	return variants, rows.Err()
}

func (r *ExperimentRepo) List(ctx context.Context) ([]domain.Experiment, error) {
	const q = `
		SELECT id, name, flag_key, status, owner_id, audience_percentage, config_version, description, created_at, updated_at
		FROM experiments ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	experiments := make([]domain.Experiment, 0)
	for rows.Next() {
		var exp domain.Experiment
		var descriptionRaw *string
		if err := rows.Scan(&exp.ID, &exp.Name, &exp.FlagKey, &exp.Status, &exp.OwnerID, &exp.AudiencePercentage,
			&exp.ConfigVersion, &descriptionRaw, &exp.CreatedAt, &exp.UpdatedAt); err != nil {
			return nil, err
		}
		if descriptionRaw != nil {
			exp.Description = *descriptionRaw
		}
		experiments = append(experiments, exp)
	}
	return experiments, rows.Err()
}

func (r *ExperimentRepo) Update(ctx context.Context, exp *domain.Experiment) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	targetingJSON, _ := json.Marshal(exp.TargetingRules)
	var winnerVariantID, conclusionType interface{}
	if exp.WinnerVariantID != nil {
		winnerVariantID = *exp.WinnerVariantID
	}
	if exp.ConclusionType != nil {
		conclusionType = string(*exp.ConclusionType)
	}
	conflictPolicy := string(exp.ConflictPolicy)
	if conflictPolicy == "" {
		conflictPolicy = "mutual_exclusion"
	}
	const q = `
		UPDATE experiments SET name = $1, status = $2, audience_percentage = $3, targeting_rules = $4,
			config_version = $5, description = $6, hypothesis = $7, conclusion_type = $8, conclusion_comment = $9,
			winner_variant_id = $10, guardrail_rollback = $11, paused_by_guardrail = $12,
			conflict_domains = $13, conflict_policy = $14, priority = $15, bid = $16,
			updated_at = NOW(), started_at = $17, completed_at = $18
		WHERE id = $19`
	tag, err := tx.Exec(ctx, q,
		exp.Name, exp.Status, exp.AudiencePercentage, targetingJSON, exp.ConfigVersion,
		exp.Description, exp.Hypothesis, conclusionType, exp.ConclusionComment,
		winnerVariantID, exp.GuardrailRollback, exp.PausedByGuardrail,
		exp.ConflictDomains, conflictPolicy, exp.Priority, exp.Bid,
		exp.StartedAt, exp.CompletedAt, exp.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	if exp.Status == domain.StatusDraft && len(exp.Variants) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM experiment_variants WHERE experiment_id = $1`, exp.ID); err != nil {
			return err
		}
		for i := range exp.Variants {
			exp.Variants[i].ExperimentID = exp.ID
			valJSON, err := json.Marshal(exp.Variants[i].Value)
			if err != nil {
				return err
			}
			const vq = `
				INSERT INTO experiment_variants (experiment_id, key, value, weight, is_control)
				VALUES ($1, $2, $3, $4, $5)
				RETURNING id, created_at`
			if err := tx.QueryRow(ctx, vq,
				exp.Variants[i].ExperimentID, exp.Variants[i].Key, valJSON,
				exp.Variants[i].Weight, exp.Variants[i].IsControl).
				Scan(&exp.Variants[i].ID, &exp.Variants[i].CreatedAt); err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *ExperimentRepo) SaveVersion(ctx context.Context, experimentID string, version int, snapshot interface{}, changedBy string) error {
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	const q = `
		INSERT INTO experiment_versions (experiment_id, version, config_snapshot, changed_by)
		VALUES ($1, $2, $3, $4)`
	_, err = r.pool.Exec(ctx, q, experimentID, version, raw, changedBy)
	return err
}

func (r *ExperimentRepo) GetRunningByFlagKeys(ctx context.Context, flagKeys []string) ([]domain.Experiment, error) {
	if len(flagKeys) == 0 {
		return make([]domain.Experiment, 0), nil
	}
	const q = `
		SELECT id, name, flag_key, status, owner_id, audience_percentage, targeting_rules::text, config_version,
			COALESCE(guardrail_rollback, false), COALESCE(paused_by_guardrail, false),
			conflict_domains, COALESCE(conflict_policy, 'mutual_exclusion'), COALESCE(priority, 0), COALESCE(bid, 0)
		FROM experiments WHERE status = 'running' AND flag_key = ANY($1) ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, flagKeys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	experiments := make([]domain.Experiment, 0)
	for rows.Next() {
		var exp domain.Experiment
		var targetingRaw *string
		var conflictPolicyRaw string
		if err := rows.Scan(&exp.ID, &exp.Name, &exp.FlagKey, &exp.Status, &exp.OwnerID, &exp.AudiencePercentage, &targetingRaw, &exp.ConfigVersion, &exp.GuardrailRollback, &exp.PausedByGuardrail, &exp.ConflictDomains, &conflictPolicyRaw, &exp.Priority, &exp.Bid); err != nil {
			return nil, err
		}
		if conflictPolicyRaw != "" {
			exp.ConflictPolicy = domain.ConflictPolicy(conflictPolicyRaw)
		} else {
			exp.ConflictPolicy = domain.PolicyMutualExclusion
		}
		if targetingRaw != nil && *targetingRaw != "" {
			var tr domain.TargetingRule
			if err := json.Unmarshal([]byte(*targetingRaw), &tr); err == nil {
				exp.TargetingRules = &tr
			}
		}
		variants, err := r.getVariants(ctx, exp.ID)
		if err != nil {
			return nil, err
		}
		exp.Variants = variants
		experiments = append(experiments, exp)
	}
	return experiments, rows.Err()
}

func (r *ExperimentRepo) SetGuardrailRollback(ctx context.Context, experimentID string, rollback bool) error {
	const q = `UPDATE experiments SET guardrail_rollback = $1, updated_at = NOW() WHERE id = $2`
	tag, err := r.pool.Exec(ctx, q, rollback, experimentID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ExperimentRepo) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeExperimentID string) (bool, error) {
	excl := excludeExperimentID
	if excl == "" {
		excl = "00000000-0000-0000-0000-000000000000"
	}
	const q = `
		SELECT EXISTS(
			SELECT 1 FROM experiments
			WHERE flag_key = $1 AND status IN ('running', 'paused') AND id != $2::uuid
		)`
	var exists bool
	err := r.pool.QueryRow(ctx, q, flagKey, excl).Scan(&exists)
	return exists, err
}
