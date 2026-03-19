package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/metrics"
	"github.com/lotty-org/lotty/internal/repository"
	"github.com/lotty-org/lotty/pkg/hasher"
)

type Decision struct {
	FlagKey      string      `json:"flag_key"`
	Value        interface{} `json:"value"`
	DecisionID   string      `json:"decision_id"`
	ExperimentID *string     `json:"experiment_id,omitempty"`
	VariantID    *string     `json:"variant_id,omitempty"`
	Reason       string      `json:"reason"`
	Applied      bool        `json:"applied"`
}

type ConflictResolved struct {
	Domain     string   `json:"domain"`
	Winner     string   `json:"winner"`
	Losers     []string `json:"losers"`
	Policy     string   `json:"policy"`
	Reason     string   `json:"reason"`
	DecisionID string   `json:"decision_id"`
}

type DecideResult struct {
	Decisions         []Decision         `json:"decisions"`
	ConflictsResolved []ConflictResolved `json:"conflicts_resolved,omitempty"`
}

type DecideUseCase struct {
	flagRepo          repository.FlagRepository
	expRepo           repository.ExperimentRepository
	decisionRepo      repository.DecisionRepository
	conflictAuditRepo repository.ConflictAuditRepository
	policy            domain.ParticipationPolicy
	conflictConfig    ConflictConfig
}

func NewDecideUseCase(
	flagRepo repository.FlagRepository,
	expRepo repository.ExperimentRepository,
	decisionRepo repository.DecisionRepository,
	conflictAuditRepo repository.ConflictAuditRepository,
	policy domain.ParticipationPolicy,
	conflictConfig ConflictConfig,
) *DecideUseCase {
	return &DecideUseCase{
		flagRepo:          flagRepo,
		expRepo:           expRepo,
		decisionRepo:      decisionRepo,
		conflictAuditRepo: conflictAuditRepo,
		policy:            policy,
		conflictConfig:    conflictConfig,
	}
}

func (uc *DecideUseCase) Decide(ctx context.Context, subjectID string, attributes map[string]interface{}, flagKeys []string) (*DecideResult, error) {
	metrics.DecideRequestsTotal.Inc()
	result := &DecideResult{Decisions: make([]Decision, 0), ConflictsResolved: make([]ConflictResolved, 0)}
	if len(flagKeys) == 0 {
		return result, nil
	}

	flags, err := uc.flagRepo.GetByKeys(ctx, flagKeys)
	if err != nil {
		return nil, err
	}
	flagsByKey := make(map[string]*domain.FeatureFlag)
	for i := range flags {
		flagsByKey[flags[i].Key] = &flags[i]
	}

	experiments, err := uc.expRepo.GetRunningByFlagKeys(ctx, flagKeys)
	if err != nil {
		return nil, err
	}
	expByFlagKey := make(map[string]*domain.Experiment)
	for i := range experiments {
		expByFlagKey[experiments[i].FlagKey] = &experiments[i]
	}

	flagKeyToDecision := make(map[string]Decision)

	type candidate struct {
		flag    *domain.FeatureFlag
		exp     *domain.Experiment
		variant *domain.Variant
	}
	candidates := make([]candidate, 0)
	for _, key := range flagKeys {
		flag, ok := flagsByKey[key]
		if !ok {
			slog.Warn("flag not found for decide", "flag_key", key)
			continue
		}
		exp := expByFlagKey[key]
		if exp == nil || exp.Status != domain.StatusRunning {
			dec, err := uc.saveDefault(ctx, subjectID, flag, 0)
			if err != nil {
				return nil, err
			}
			flagKeyToDecision[key] = dec
			continue
		}

		existing, err := uc.decisionRepo.GetBySubjectAndFlag(ctx, subjectID, flag.Key, exp.ConfigVersion)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			val := uc.resolveValue(flag, exp, existing)
			applied := existing.ExperimentID != nil && existing.Reason != "not_applied_conflict"
			flagKeyToDecision[key] = Decision{
				FlagKey:      existing.FlagKey,
				Value:        val,
				DecisionID:   existing.ID,
				ExperimentID: existing.ExperimentID,
				VariantID:    existing.VariantID,
				Reason:       existing.Reason,
				Applied:      applied,
			}
			continue
		}

		if uc.policy.MaxActiveExperiments > 0 {
			count, err := uc.decisionRepo.CountActiveBySubject(ctx, subjectID)
			if err != nil {
				return nil, err
			}
			if count >= uc.policy.MaxActiveExperiments {
				dec, err := uc.saveDefault(ctx, subjectID, flag, exp.ConfigVersion)
				if err != nil {
					return nil, err
				}
				flagKeyToDecision[key] = dec
				continue
			}
		}
		if uc.policy.CooldownHours > 0 {
			last, err := uc.decisionRepo.GetLastParticipation(ctx, subjectID)
			if err != nil {
				return nil, err
			}
			if last != nil {
				cooldownEnd := last.CreatedAt.Add(time.Duration(uc.policy.CooldownHours) * time.Hour)
				if time.Now().Before(cooldownEnd) {
					dec, err := uc.saveDefault(ctx, subjectID, flag, exp.ConfigVersion)
					if err != nil {
						return nil, err
					}
					flagKeyToDecision[key] = dec
					continue
				}
			}
		}

		if exp.TargetingRules != nil && !exp.TargetingRules.IsEmpty() && !exp.TargetingRules.Evaluate(attributes) {
			dec, err := uc.saveDefault(ctx, subjectID, flag, exp.ConfigVersion)
			if err != nil {
				return nil, err
			}
			flagKeyToDecision[key] = dec
			continue
		}

		var variant *domain.Variant
		if exp.GuardrailRollback {
			for i := range exp.Variants {
				if exp.Variants[i].IsControl {
					variant = &exp.Variants[i]
					break
				}
			}
		}
		if variant == nil {
			bucket := hasher.AssignBucket(exp.ID, subjectID)
			variant = hasher.SelectVariant(bucket, exp.Variants, exp.AudiencePercentage)
		}
		if variant == nil {
			dec, err := uc.saveDefault(ctx, subjectID, flag, exp.ConfigVersion)
			if err != nil {
				return nil, err
			}
			flagKeyToDecision[key] = dec
			continue
		}

		candidates = append(candidates, candidate{flag, exp, variant})
	}

	domainToExps := make(map[string][]*domain.Experiment)
	for _, c := range candidates {
		for _, d := range c.exp.ConflictDomains {
			if d != "" {
				domainToExps[d] = append(domainToExps[d], c.exp)
			}
		}
	}
	for d := range domainToExps {
		domainToExps[d] = uniqueExperiments(domainToExps[d])
	}

	loserIDs := make(map[string]bool)
	var conflictsResolved []ConflictResolved
	for domain, exps := range domainToExps {
		if len(exps) <= 1 {
			continue
		}
		res := ResolveDomainConflict(subjectID, domain, exps, uc.conflictConfig)
		if res.Winner == nil {
			continue
		}
		for _, loser := range res.Losers {
			loserIDs[loser.ID] = true
		}
		if len(res.Losers) > 0 {
			conflictsResolved = append(conflictsResolved, ConflictResolved{
				Domain: domain,
				Winner: res.Winner.ID,
				Losers: experimentIDs(res.Losers),
				Policy: res.Policy,
				Reason: res.Reason,
			})
		}
	}

	for _, c := range candidates {
		if loserIDs[c.exp.ID] {
			record := &domain.DecisionRecord{
				SubjectID:     subjectID,
				FlagKey:       c.flag.Key,
				ConfigVersion: c.exp.ConfigVersion,
				Reason:        "not_applied_conflict",
			}
			if err := uc.decisionRepo.Save(ctx, record); err != nil {
				return nil, err
			}
			dec := Decision{
				FlagKey:    c.flag.Key,
				Value:      c.flag.DefaultValue,
				DecisionID: "",
				Reason:     "not_applied_conflict",
				Applied:    false,
			}
			flagKeyToDecision[c.flag.Key] = dec
			for i := range conflictsResolved {
				if conflictsResolved[i].Winner == c.exp.ID {
					break
				}
			}
			continue
		}
		record := &domain.DecisionRecord{
			SubjectID:     subjectID,
			FlagKey:       c.flag.Key,
			ExperimentID:  &c.exp.ID,
			VariantID:     &c.variant.ID,
			ConfigVersion: c.exp.ConfigVersion,
			Reason:        "experiment",
		}
		if err := uc.decisionRepo.Save(ctx, record); err != nil {
			return nil, err
		}
		flagKeyToDecision[c.flag.Key] = Decision{
			FlagKey:      c.flag.Key,
			Value:        c.variant.Value,
			DecisionID:   record.ID,
			ExperimentID: &c.exp.ID,
			VariantID:    &c.variant.ID,
			Reason:       "experiment",
			Applied:      true,
		}
		for i := range conflictsResolved {
			if conflictsResolved[i].Winner == c.exp.ID {
				conflictsResolved[i].DecisionID = record.ID
				break
			}
		}
	}

	for _, cr := range conflictsResolved {
		if cr.DecisionID == "" {
			continue
		}
		payload := map[string]interface{}{
			"subject_id": subjectID,
			"domain":     cr.Domain,
			"winner":     cr.Winner,
			"losers":     cr.Losers,
			"policy":     cr.Policy,
			"reason":     cr.Reason,
		}
		entry := &domain.ConflictAuditEntry{
			DecisionID:         cr.DecisionID,
			SubjectID:          subjectID,
			Domain:             cr.Domain,
			WinnerExperimentID: cr.Winner,
			LoserExperimentIDs: cr.Losers,
			Policy:             cr.Policy,
			Reason:             cr.Reason,
			Payload:            payload,
		}
		if err := uc.conflictAuditRepo.Insert(ctx, entry); err != nil {
			slog.Error("conflict_audit insert failed", "error", err)
		}
	}

	result.Decisions = result.Decisions[:0]
	for _, key := range flagKeys {
		if d, ok := flagKeyToDecision[key]; ok {
			result.Decisions = append(result.Decisions, d)
		}
	}
	result.ConflictsResolved = conflictsResolved
	return result, nil
}

func uniqueExperiments(exps []*domain.Experiment) []*domain.Experiment {
	seen := make(map[string]bool)
	var out []*domain.Experiment
	for _, e := range exps {
		if !seen[e.ID] {
			seen[e.ID] = true
			out = append(out, e)
		}
	}
	return out
}

func experimentIDs(exps []*domain.Experiment) []string {
	ids := make([]string, len(exps))
	for i, e := range exps {
		ids[i] = e.ID
	}
	return ids
}

func (uc *DecideUseCase) saveDefault(ctx context.Context, subjectID string, flag *domain.FeatureFlag, configVersion int) (Decision, error) {
	record := &domain.DecisionRecord{
		SubjectID:     subjectID,
		FlagKey:       flag.Key,
		ConfigVersion: configVersion,
		Reason:        "default",
	}
	if err := uc.decisionRepo.Save(ctx, record); err != nil {
		return Decision{}, err
	}
	return Decision{
		FlagKey:    flag.Key,
		Value:      flag.DefaultValue,
		DecisionID: record.ID,
		Reason:     "default",
		Applied:    false,
	}, nil
}

func (uc *DecideUseCase) resolveValue(flag *domain.FeatureFlag, exp *domain.Experiment, rec *domain.DecisionRecord) interface{} {
	if rec.VariantID == nil {
		return flag.DefaultValue
	}
	for _, v := range exp.Variants {
		if v.ID == *rec.VariantID {
			return v.Value
		}
	}
	return flag.DefaultValue
}
