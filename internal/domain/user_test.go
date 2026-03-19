package domain

import "testing"

func TestValidRole(t *testing.T) {
	tests := []struct {
		r    Role
		want bool
	}{
		{RoleAdmin, true},
		{RoleExperimenter, true},
		{RoleApprover, true},
		{RoleViewer, true},
		{Role(""), false},
		{Role("invalid"), false},
	}
	for _, tt := range tests {
		got := ValidRole(tt.r)
		if got != tt.want {
			t.Errorf("ValidRole(%q) = %v, want %v", tt.r, got, tt.want)
		}
	}
}
