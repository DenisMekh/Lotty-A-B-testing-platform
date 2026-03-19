package usecase

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestResolveDomainConflict_SingleExperiment_NoConflict(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "test-secret")
	defer os.Unsetenv("CONFLICT_SECRET")
	cfg := ConflictConfig{Secret: "test-secret"}

	exp := &domain.Experiment{ID: "exp-1", ConflictDomains: []string{"checkout"}, ConflictPolicy: domain.PolicyMutualExclusion}
	res := ResolveDomainConflict("u-01", "checkout", []*domain.Experiment{exp}, cfg)

	require.NotNil(t, res.Winner)
	assert.Equal(t, "exp-1", res.Winner.ID)
	assert.Empty(t, res.Losers)
	assert.Equal(t, "no_conflict", res.Reason)
}

func TestResolveDomainConflict_PriorityChoosesHighest(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "test-secret")
	defer os.Unsetenv("CONFLICT_SECRET")
	cfg := ConflictConfig{Secret: "test-secret"}

	exps := []*domain.Experiment{
		{ID: "exp-lo", ConflictPolicy: domain.PolicyPriority, Priority: 1},
		{ID: "exp-hi", ConflictPolicy: domain.PolicyPriority, Priority: 10},
		{ID: "exp-mid", ConflictPolicy: domain.PolicyPriority, Priority: 5},
	}
	res := ResolveDomainConflict("u-01", "checkout", exps, cfg)

	require.NotNil(t, res.Winner)
	assert.Equal(t, "exp-hi", res.Winner.ID)
	assert.Len(t, res.Losers, 2)
	assert.Equal(t, "higher_priority", res.Reason)
}

func TestResolveDomainConflict_EqualPriority_DeterministicTieBreaker(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "test-secret")
	defer os.Unsetenv("CONFLICT_SECRET")
	cfg := ConflictConfig{Secret: "test-secret"}

	exps := []*domain.Experiment{
		{ID: "exp-a", ConflictPolicy: domain.PolicyMutualExclusion, Priority: 0},
		{ID: "exp-b", ConflictPolicy: domain.PolicyMutualExclusion, Priority: 0},
	}
	res1 := ResolveDomainConflict("u-01", "checkout", exps, cfg)
	res2 := ResolveDomainConflict("u-01", "checkout", exps, cfg)

	require.NotNil(t, res1.Winner)
	require.NotNil(t, res2.Winner)
	assert.Equal(t, res1.Winner.ID, res2.Winner.ID, "повторный вызов должен дать того же победителя")
}

func TestResolveDomainConflict_BidChoosesHighestBid(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "test-secret")
	defer os.Unsetenv("CONFLICT_SECRET")
	cfg := ConflictConfig{Secret: "test-secret"}

	exps := []*domain.Experiment{
		{ID: "exp-lo", ConflictPolicy: domain.PolicyBid, Bid: 1.5},
		{ID: "exp-hi", ConflictPolicy: domain.PolicyBid, Bid: 99.9},
		{ID: "exp-mid", ConflictPolicy: domain.PolicyBid, Bid: 50.0},
	}
	res := ResolveDomainConflict("u-01", "checkout", exps, cfg)

	require.NotNil(t, res.Winner)
	assert.Equal(t, "exp-hi", res.Winner.ID)
	assert.Equal(t, "higher_bid", res.Reason)
}

func TestResolveDomainConflict_MixedPolicies_UsesGroupPolicyRule(t *testing.T) {
	os.Setenv("CONFLICT_SECRET", "test-secret")
	defer os.Unsetenv("CONFLICT_SECRET")
	cfg := ConflictConfig{Secret: "test-secret"}

	exps := []*domain.Experiment{
		{ID: "exp-bid", ConflictPolicy: domain.PolicyBid, Bid: 100},
		{ID: "exp-prio", ConflictPolicy: domain.PolicyPriority, Priority: 1},
	}
	res := ResolveDomainConflict("u-01", "checkout", exps, cfg)

	require.NotNil(t, res.Winner)
	assert.Equal(t, "exp-prio", res.Winner.ID)
}

func TestResolveDomainConflict_EmptyExperiments(t *testing.T) {
	cfg := ConflictConfig{Secret: "x"}
	res := ResolveDomainConflict("u-01", "checkout", nil, cfg)
	assert.Nil(t, res.Winner)
	assert.Nil(t, res.Losers)
	assert.Equal(t, "checkout", res.Domain)
}
