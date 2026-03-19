package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/domain"
)

type LearningRepo struct {
	pool *pgxpool.Pool
}

func NewLearningRepo(pool *pgxpool.Pool) *LearningRepo {
	return &LearningRepo{pool: pool}
}

func (r *LearningRepo) Create(ctx context.Context, l *domain.Learning) error {
	const q = `
		INSERT INTO learnings (experiment_id, experiment_name, flag_key, hypothesis, primary_metric,
			guardrails_used, result, result_comment, winner_variant, targeting_summary, tags, notes,
			report_link, ticket_link, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at`
	guardrails := l.GuardrailsUsed
	if guardrails == nil {
		guardrails = []string{}
	}
	tags := l.Tags
	if tags == nil {
		tags = []string{}
	}
	return r.pool.QueryRow(ctx, q,
		l.ExperimentID, l.ExperimentName, l.FlagKey, l.Hypothesis, l.PrimaryMetric,
		guardrails, l.Result, l.ResultComment, l.WinnerVariant, l.TargetingSummary,
		tags, l.Notes, l.ReportLink, l.TicketLink, l.CreatedBy).
		Scan(&l.ID, &l.CreatedAt, &l.UpdatedAt)
}

func (r *LearningRepo) GetByID(ctx context.Context, id string) (*domain.Learning, error) {
	const q = `
		SELECT id, experiment_id, experiment_name, flag_key, hypothesis, primary_metric,
			guardrails_used, result, result_comment, winner_variant, targeting_summary, tags, notes,
			report_link, ticket_link, created_by, created_at, updated_at
		FROM learnings WHERE id = $1`
	l, err := r.scanLearning(r.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *LearningRepo) GetByExperimentID(ctx context.Context, experimentID string) (*domain.Learning, error) {
	const q = `
		SELECT id, experiment_id, experiment_name, flag_key, hypothesis, primary_metric,
			guardrails_used, result, result_comment, winner_variant, targeting_summary, tags, notes,
			report_link, ticket_link, created_by, created_at, updated_at
		FROM learnings WHERE experiment_id = $1`
	l, err := r.scanLearning(r.pool.QueryRow(ctx, q, experimentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *LearningRepo) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM learnings WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *LearningRepo) Update(ctx context.Context, l *domain.Learning) error {
	guardrails := l.GuardrailsUsed
	if guardrails == nil {
		guardrails = []string{}
	}
	tags := l.Tags
	if tags == nil {
		tags = []string{}
	}
	const q = `
		UPDATE learnings SET experiment_name = $1, flag_key = $2, hypothesis = $3, primary_metric = $4,
			guardrails_used = $5, result = $6, result_comment = $7, winner_variant = $8,
			targeting_summary = $9, tags = $10, notes = $11, report_link = $12, ticket_link = $13,
			updated_at = NOW()
		WHERE id = $14`
	tag, err := r.pool.Exec(ctx, q,
		l.ExperimentName, l.FlagKey, l.Hypothesis, l.PrimaryMetric,
		guardrails, l.Result, l.ResultComment, l.WinnerVariant, l.TargetingSummary,
		tags, l.Notes, l.ReportLink, l.TicketLink, l.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	_ = r.pool.QueryRow(ctx, `SELECT updated_at FROM learnings WHERE id = $1`, l.ID).Scan(&l.UpdatedAt)
	return nil
}

func (r *LearningRepo) Search(ctx context.Context, filter domain.LearningFilter) ([]domain.Learning, error) {
	var conds []string
	var args []interface{}
	argNum := 1

	if filter.Query != "" {
		conds = append(conds, fmt.Sprintf("fts @@ plainto_tsquery('russian', $%d)", argNum))
		args = append(args, filter.Query)
		argNum++
	}
	if filter.FlagKey != "" {
		conds = append(conds, fmt.Sprintf("flag_key = $%d", argNum))
		args = append(args, filter.FlagKey)
		argNum++
	}
	if filter.OwnerID != "" {
		conds = append(conds, fmt.Sprintf("created_by = $%d", argNum))
		args = append(args, filter.OwnerID)
		argNum++
	}
	if filter.Result != "" {
		conds = append(conds, fmt.Sprintf("result = $%d", argNum))
		args = append(args, filter.Result)
		argNum++
	}
	if filter.Tag != "" {
		conds = append(conds, fmt.Sprintf("tags @> $%d::text[]", argNum))
		args = append(args, []string{filter.Tag})
		argNum++
	}
	if filter.PrimaryMetric != "" {
		conds = append(conds, fmt.Sprintf("primary_metric = $%d", argNum))
		args = append(args, filter.PrimaryMetric)
		argNum++
	}
	if filter.DateFrom != nil {
		conds = append(conds, fmt.Sprintf("created_at >= $%d", argNum))
		args = append(args, *filter.DateFrom)
		argNum++
	}
	if filter.DateTo != nil {
		conds = append(conds, fmt.Sprintf("created_at <= $%d", argNum))
		args = append(args, *filter.DateTo)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	q := `SELECT id, experiment_id, experiment_name, flag_key, hypothesis, primary_metric,
		guardrails_used, result, result_comment, winner_variant, targeting_summary, tags, notes,
		report_link, ticket_link, created_by, created_at, updated_at
		FROM learnings` + where + ` ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Learning
	for rows.Next() {
		l, err := r.scanLearningFromRows(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *l)
	}
	return list, rows.Err()
}

func (r *LearningRepo) FindSimilar(ctx context.Context, experimentID string, limit int) ([]domain.SimilarLearningMatch, error) {
	ref, err := r.GetByExperimentID(ctx, experimentID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	var refFlagKey, refPrimaryMetric, refResult string
	var refTags []string
	if ref != nil {
		refFlagKey = ref.FlagKey
		refPrimaryMetric = ref.PrimaryMetric
		refResult = string(ref.Result)
		refTags = ref.Tags
	} else {
		var flagKey string
		err := r.pool.QueryRow(ctx, `SELECT flag_key FROM experiments WHERE id = $1`, experimentID).Scan(&flagKey)
		if errors.Is(err, pgx.ErrNoRows) {
			return []domain.SimilarLearningMatch{}, nil
		}
		if err != nil {
			return nil, err
		}
		refFlagKey = flagKey
	}

	const q = `
		SELECT id, experiment_id, experiment_name, flag_key, hypothesis, primary_metric,
			guardrails_used, result, result_comment, winner_variant, targeting_summary, tags, notes,
			report_link, ticket_link, created_by, created_at, updated_at
		FROM learnings
		WHERE experiment_id != $1
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, experimentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []domain.SimilarLearningMatch
	for rows.Next() {
		l, err := r.scanLearningFromRows(rows)
		if err != nil {
			return nil, err
		}
		score, reasons := computeSimilarity(refFlagKey, refPrimaryMetric, refResult, refTags, l)
		if score > 0 {
			matches = append(matches, domain.SimilarLearningMatch{Learning: *l, MatchScore: score, MatchReasons: reasons})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sortSimilarMatches(matches)
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func computeSimilarity(refFlag, refMetric, refResult string, refTags []string, l *domain.Learning) (float64, []string) {
	var score float64
	var reasons []string
	if refFlag != "" && l.FlagKey == refFlag {
		score += 3.0
		reasons = append(reasons, "same flag")
	}
	addedTags := make(map[string]bool)
	for _, t := range refTags {
		for _, lt := range l.Tags {
			if t == lt && !addedTags[t] {
				score += 2.0
				reasons = append(reasons, "shared tag: "+t)
				addedTags[t] = true
				break
			}
		}
	}
	if refMetric != "" && l.PrimaryMetric == refMetric {
		score += 1.5
		reasons = append(reasons, "same primary metric")
	}
	if refResult != "" && string(l.Result) == refResult {
		score += 1.0
		reasons = append(reasons, "same result")
	}
	return score, reasons
}

func sortSimilarMatches(matches []domain.SimilarLearningMatch) {
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].MatchScore > matches[i].MatchScore {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}
}

func (r *LearningRepo) scanLearning(row pgx.Row) (*domain.Learning, error) {
	var l domain.Learning
	var guardrails, tags []string
	err := row.Scan(
		&l.ID, &l.ExperimentID, &l.ExperimentName, &l.FlagKey, &l.Hypothesis, &l.PrimaryMetric,
		&guardrails, &l.Result, &l.ResultComment, &l.WinnerVariant, &l.TargetingSummary, &tags,
		&l.Notes, &l.ReportLink, &l.TicketLink, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return nil, err
	}
	l.GuardrailsUsed = guardrails
	l.Tags = tags
	return &l, nil
}

func (r *LearningRepo) scanLearningFromRows(rows pgx.Rows) (*domain.Learning, error) {
	var l domain.Learning
	var guardrails, tags []string
	err := rows.Scan(
		&l.ID, &l.ExperimentID, &l.ExperimentName, &l.FlagKey, &l.Hypothesis, &l.PrimaryMetric,
		&guardrails, &l.Result, &l.ResultComment, &l.WinnerVariant, &l.TargetingSummary, &tags,
		&l.Notes, &l.ReportLink, &l.TicketLink, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return nil, err
	}
	l.GuardrailsUsed = guardrails
	l.Tags = tags
	return &l, nil
}
