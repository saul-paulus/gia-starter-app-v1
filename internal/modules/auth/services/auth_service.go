package services

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gia-starter-app-V1/internal/modules/auth/dto"
	"gia-starter-app-V1/internal/modules/auth/repositories"
	sharedAuth "gia-starter-app-V1/internal/shared/auth"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
}

type authService struct {
	repo     repositories.AuthRepository
	secret   string
	tokenTTL time.Duration
	now      func() time.Time
}

func NewAuthService(repo repositories.AuthRepository, secret string, tokenTTL time.Duration) AuthService {
	return &authService{
		repo:     repo,
		secret:   secret,
		tokenTTL: tokenTTL,
		now:      time.Now,
	}
}

func (s *authService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	if len(s.secret) < 32 || s.tokenTTL <= 0 {
		return nil, appErrors.ErrInternal
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.repo.FindByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidCredentialsError()
	}
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	if user == nil || user.ID == 0 || !user.IsActive {
		return nil, invalidCredentialsError()
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, invalidCredentialsError()
	}

	now := s.now()
	expiresAt := now.Add(s.tokenTTL)
	claims := sharedAuth.Claims{
		Role: user.RoleID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    sharedAuth.TokenIssuer,
			Audience:  jwt.ClaimStrings{sharedAuth.TokenAudience},
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.secret))
	if err != nil {
		return nil, appErrors.ErrInternal
	}

	return &dto.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.tokenTTL.Seconds()),
	}, nil
}

func invalidCredentialsError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
}
