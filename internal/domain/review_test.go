package domain

import "testing"

func TestValidReviewDecision(t *testing.T) {
	tests := []struct {
		d    ReviewDecision
		want bool
	}{
		{ReviewApproved, true},
		{ReviewRejected, true},
		{ReviewChangesRequested, true},
		{ReviewDecision(""), false},
		{ReviewDecision("invalid"), false},
	}
	for _, tt := range tests {
		got := ValidReviewDecision(tt.d)
		if got != tt.want {
			t.Errorf("ValidReviewDecision(%q) = %v, want %v", tt.d, got, tt.want)
		}
	}
}
