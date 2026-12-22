package dto

// UpdateUser is the admin request payload for partial user updates.
// @Description Request body for PUT /users/{id}; omitted fields are left unchanged.
type UpdateUser struct {
	Username *string `json:"username" binding:"omitempty,min=3,max=100" example:"john_doe"`
	Email    *string `json:"email" binding:"omitempty,email,max=254" example:"john@example.com"`
	Password *string `json:"password" binding:"omitempty,min=8,max=72" example:"newsecretpassword"`
	RoleID   *int    `json:"role_id" binding:"omitempty,oneof=1 2" example:"2"`
	IsActive *bool   `json:"is_active" example:"true"`
}
