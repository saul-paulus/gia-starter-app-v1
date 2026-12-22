package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254" example:"user@example.com"`
	Password string `json:"password" binding:"required,min=8,max=72" example:"secretpassword"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}
