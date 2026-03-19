package usecase

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"log/slog"

	"github.com/lotty-org/lotty/internal/domain"
)

type ConflictResolution struct {
	Domain     string
	Winner     *domain.Experiment
	Losers     []*domain.Experiment
	Policy     string
	Reason     string
	DecisionID string
}

type ConflictConfig struct {
	Secret string
}

const testSalt = "test-salt-for-conflict-tiebreaker"

func ResolveDomainConflict(subjectID, domainName string, experiments []*domain.Experiment, cfg ConflictConfig) ConflictResolution {
	if len(experiments) == 0 {
		return ConflictResolution{Domain: domainName}
	}
	if len(experiments) == 1 {
		return ConflictResolution{
			Domain:     domainName,
			Winner:     experiments[0],
			Losers:     nil,
			Policy:     experiments[0].ConflictPolicy.String(),
			Reason:     "no_conflict",
			DecisionID: "",
		}
	}

	secret := cfg.Secret
	if secret == "" {
		slog.Warn("CONFLICT_SECRET не задан, используется тестовая salt - не для production")
		secret = testSalt
	}

	policy := resolveGroupPolicy(experiments)

	var winner *domain.Experiment
	var reason string

	switch policy {
	case domain.PolicyPriority:
		winner, reason = selectByPriority(experiments, subjectID, secret)
	case domain.PolicyBid:
		winner, reason = selectByBid(experiments, subjectID, secret)
	default:
		winner, reason = selectByTieBreaker(experiments, subjectID, secret)
	}

	losers := make([]*domain.Experiment, 0, len(experiments)-1)
	for _, e := range experiments {
		if e.ID != winner.ID {
			losers = append(losers, e)
		}
	}

	return ConflictResolution{
		Domain:     domainName,
		Winner:     winner,
		Losers:     losers,
		Policy:     policy.String(),
		Reason:     reason,
		DecisionID: "",
	}
}

func resolveGroupPolicy(experiments []*domain.Experiment) domain.ConflictPolicy {
	first := experiments[0].ConflictPolicy
	for _, e := range experiments[1:] {
		if e.ConflictPolicy != first {
			var top domain.ConflictPolicy
			topRank := -1
			for _, ex := range experiments {
				r := ex.ConflictPolicy.Rank()
				if r > topRank {
					topRank = r
					top = ex.ConflictPolicy
				}
			}
			return top
		}
	}
	return first
}

func selectByPriority(experiments []*domain.Experiment, subjectID, secret string) (*domain.Experiment, string) {
	var best *domain.Experiment
	bestPriority := -1
	var candidates []*domain.Experiment
	for _, e := range experiments {
		p := e.Priority
		if p > bestPriority {
			bestPriority = p
			best = e
			candidates = []*domain.Experiment{e}
		} else if p == bestPriority {
			candidates = append(candidates, e)
		}
	}
	if len(candidates) == 1 {
		return best, "higher_priority"
	}
	w := tieBreak(candidates, subjectID, secret)
	return w, "tie_breaker"
}

func selectByBid(experiments []*domain.Experiment, subjectID, secret string) (*domain.Experiment, string) {
	var best *domain.Experiment
	bestBid := -1.0
	var candidates []*domain.Experiment
	for _, e := range experiments {
		b := e.Bid
		if b > bestBid {
			bestBid = b
			best = e
			candidates = []*domain.Experiment{e}
		} else if b == bestBid {
			candidates = append(candidates, e)
		}
	}
	if len(candidates) == 1 {
		return best, "higher_bid"
	}
	w := tieBreak(candidates, subjectID, secret)
	return w, "tie_breaker"
}

func selectByTieBreaker(experiments []*domain.Experiment, subjectID, secret string) (*domain.Experiment, string) {
	w := tieBreak(experiments, subjectID, secret)
	return w, "tie_breaker"
}

func tieBreak(experiments []*domain.Experiment, subjectID, secret string) *domain.Experiment {
	var best *domain.Experiment
	var bestVal uint64
	for i, e := range experiments {
		h := hmac.New(sha256.New, []byte(secret))
		_, _ = h.Write([]byte(subjectID + ":" + e.ID))
		digest := h.Sum(nil)
		val := binary.BigEndian.Uint64(digest[:8])
		if i == 0 || val > bestVal {
			bestVal = val
			best = e
		}
	}
	return best
}
