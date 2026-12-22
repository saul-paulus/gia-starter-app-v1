package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gia-starter-app-V1/internal/modules/auth/domain"
	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/ports"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"gorm.io/gorm"
)

type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	Refresh(ctx context.Context, req dto.RefreshRequest) (*dto.LoginResponse, error)
	Logout(ctx context.Context, req dto.LogoutRequest, accessToken string) error
}

type Dependencies struct {
	Repository            ports.AuthRepository
	TokenIssuer           ports.TokenIssuer
	TokenParser           ports.AccessTokenParser
	PasswordVerifier      ports.PasswordVerifier
	RefreshTokens         ports.RefreshTokenStore
	RefreshTokenGenerator ports.RefreshTokenGenerator
	AccessTokenRevocation ports.AccessTokenRevocationStore
	Clock                 ports.Clock
}

type authService struct {
	deps Dependencies
}

func NewAuthService(deps Dependencies) AuthService {
	return &authService{deps: deps}
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.deps.Repository.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidCredentialsError()
	}
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	if user == nil || user.ID == 0 || !user.IsActive {
		return nil, invalidCredentialsError()
	}
	if err := s.deps.PasswordVerifier.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, invalidCredentialsError()
	}

	return s.issueSession(ctx, user.ID, user.RoleID)
}

func (s *authService) Refresh(ctx context.Context, req dto.RefreshRequest) (*dto.LoginResponse, error) {
	rawToken := strings.TrimSpace(req.RefreshToken)
	if rawToken == "" {
		return nil, invalidRefreshTokenError()
	}
	hash := domain.HashRefreshToken(rawToken)

	stored, err := s.deps.RefreshTokens.FindByHash(ctx, hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidRefreshTokenError()
	}
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	now := s.deps.Clock.Now()
	if stored == nil || stored.UserID == 0 || stored.RevokedAt != nil || !stored.ExpiresAt.After(now) {
		return nil, invalidRefreshTokenError()
	}

	user, err := s.deps.Repository.FindByID(ctx, stored.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidRefreshTokenError()
	}
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	if user == nil || user.ID == 0 || !user.IsActive {
		return nil, invalidRefreshTokenError()
	}

	accessToken, expiresIn, err := s.deps.TokenIssuer.IssueAccessToken(ctx, ports.AccessTokenClaims{
		UserID: user.ID,
		RoleID: user.RoleID,
	})
	if err != nil {
		return nil, appErrors.ErrInternal
	}

	refreshToken, refreshExpiresAt, err := s.deps.RefreshTokenGenerator.Generate()
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	newHash := domain.HashRefreshToken(refreshToken)

	if err := s.deps.RefreshTokens.Rotate(ctx, hash, newHash, user.ID, refreshExpiresAt, now); err != nil {
		if errors.Is(err, domain.ErrRefreshTokenInvalid) {
			return nil, invalidRefreshTokenError()
		}
		return nil, appErrors.ErrInternal
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil
}

func (s *authService) Logout(ctx context.Context, req dto.LogoutRequest, accessToken string) error {
	identity, err := s.deps.TokenParser.Parse(ctx, accessToken)
	if err != nil {
		return appErrors.ErrUnauthorized
	}

	now := s.deps.Clock.Now()
	if err := s.deps.AccessTokenRevocation.Revoke(ctx, identity.JTI, identity.UserID, identity.ExpiresAt, now); err != nil {
		return appErrors.ErrInternal
	}
	if rawToken := strings.TrimSpace(req.RefreshToken); rawToken != "" {
		if err := s.deps.RefreshTokens.Revoke(ctx, domain.HashRefreshToken(rawToken), now); err != nil {
			return appErrors.ErrInternal
		}
	}
	return nil
}

func (s *authService) issueSession(ctx context.Context, userID uint, roleID int) (*dto.LoginResponse, error) {
	accessToken, expiresIn, err := s.deps.TokenIssuer.IssueAccessToken(ctx, ports.AccessTokenClaims{
		UserID: userID,
		RoleID: roleID,
	})
	if err != nil {
		return nil, appErrors.ErrInternal
	}

	refreshToken, refreshExpiresAt, err := s.deps.RefreshTokenGenerator.Generate()
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	if err := s.deps.RefreshTokens.Save(ctx, domain.HashRefreshToken(refreshToken), userID, refreshExpiresAt); err != nil {
		return nil, appErrors.ErrInternal
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil
}

func invalidCredentialsError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
}

func invalidRefreshTokenError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "invalid or expired refresh token")
}
