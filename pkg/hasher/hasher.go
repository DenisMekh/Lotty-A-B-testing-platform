package hasher

import (
	"hash/fnv"

	"github.com/lotty-org/lotty/internal/domain"
)

const bucketMod = 10000

func AssignBucket(experimentID, subjectID string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(experimentID + ":" + subjectID))
	return h.Sum32() % bucketMod
}

func SelectVariant(bucket uint32, variants []domain.Variant, audiencePercent float64) *domain.Variant {
	threshold := uint32(audiencePercent * 100)
	if threshold > bucketMod {
		threshold = bucketMod
	}
	if bucket >= threshold || threshold == 0 || len(variants) == 0 {
		return nil
	}
	var totalWeight float64
	for _, v := range variants {
		totalWeight += v.Weight
	}
	if totalWeight <= 0 {
		return nil
	}
	pos := float64(bucket) / float64(threshold) * totalWeight
	var cum float64
	for i := range variants {
		cum += variants[i].Weight
		if pos < cum {
			return &variants[i]
		}
	}
	return &variants[len(variants)-1]
}
