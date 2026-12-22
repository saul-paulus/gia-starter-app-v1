package dto

// CreateUser is the request payload for public user registration.
// @Description Request body for POST /users
type CreateUser struct {
	// Username must be between 3 and 100 characters
	// example: john_doe
	Username string `json:"username" binding:"required,min=3,max=100" example:"john_doe"`
	// Email must be a valid address and will be used as a unique identifier
	// example: john@example.com
	Email string `json:"email" binding:"required,email,max=254" example:"john@example.com"`
	// Password must contain between 8 and 72 bytes and will be hashed with bcrypt
	// example: secretpassword
	Password string `json:"password" binding:"required,min=8,max=72" example:"secretpassword"`
}
