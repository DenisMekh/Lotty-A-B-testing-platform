package hasher

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lotty-org/lotty/internal/domain"
)

func TestAssignBucket_Deterministic(t *testing.T) {
	for i := 0; i < 100; i++ {
		b1 := AssignBucket("exp-1", "sub-a")
		b2 := AssignBucket("exp-1", "sub-a")
		assert.Equal(t, b1, b2)
	}
}

func TestAssignBucket_SpreadAcrossRange(t *testing.T) {
	buckets := make(map[uint32]bool)
	for i := 0; i < 1000; i++ {
		b := AssignBucket("exp-1", fmt.Sprintf("sub-%d", i))
		buckets[b] = true
	}
	assert.Greater(t, len(buckets), 10)
}

func TestSelectVariant_ReturnsControlWhenInAudience(t *testing.T) {
	variants := []domain.Variant{
		{ID: "ctl", Value: "A", Weight: 50, IsControl: true},
		{ID: "b", Value: "B", Weight: 50, IsControl: false},
	}
	bucket := AssignBucket("exp-1", "sub-1")
	v := SelectVariant(bucket, variants, 100)
	require.NotNil(t, v)
	assert.Contains(t, []string{"ctl", "b"}, v.ID)
}

func TestSelectVariant_ReturnsNilWhenOutsideAudience(t *testing.T) {
	variants := []domain.Variant{{ID: "ctl", Value: "A", Weight: 100, IsControl: true}}
	v := SelectVariant(9999, variants, 10)
	assert.Nil(t, v)
}
