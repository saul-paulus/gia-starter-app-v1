package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/ports"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"gorm.io/gorm"
)

type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
}

type authService struct {
	repo           ports.AuthRepository
	tokenIssuer    ports.TokenIssuer
	passwordVerify ports.PasswordVerifier
}

func NewAuthService(repo ports.AuthRepository, tokenIssuer ports.TokenIssuer, passwordVerify ports.PasswordVerifier) AuthService {
	return &authService{
		repo:           repo,
		tokenIssuer:    tokenIssuer,
		passwordVerify: passwordVerify,
	}
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.repo.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidCredentialsError()
	}
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	if user == nil || user.ID == 0 || !user.IsActive {
		return nil, invalidCredentialsError()
	}
	if err := s.passwordVerify.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, invalidCredentialsError()
	}

	accessToken, expiresIn, err := s.tokenIssuer.IssueAccessToken(ctx, ports.AccessTokenClaims{
		UserID: user.ID,
		RoleID: user.RoleID,
	})
	if err != nil {
		return nil, appErrors.ErrInternal
	}

	return &dto.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	}, nil
}

func invalidCredentialsError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
}
