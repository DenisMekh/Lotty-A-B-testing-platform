package domain

import "time"

type Role string

const (
	RoleAdmin        Role = "admin"
	RoleExperimenter Role = "experimenter"
	RoleApprover     Role = "approver"
	RoleViewer       Role = "viewer"
)

var validRoles = map[Role]struct{}{
	RoleAdmin:        {},
	RoleExperimenter: {},
	RoleApprover:     {},
	RoleViewer:       {},
}

func ValidRole(r Role) bool {
	_, ok := validRoles[r]
	return ok
}

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
