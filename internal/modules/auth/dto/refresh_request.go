package dto

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"<refresh-token>"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" example:"<refresh-token>"`
}
