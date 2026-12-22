package domain

// AuthAccount is the pure domain read model required by authentication.
type AuthAccount struct {
	ID           uint
	Email        string
	PasswordHash string
	RoleID       int
	IsActive     bool
}
