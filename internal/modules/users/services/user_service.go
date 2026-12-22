package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/ports"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type UsersService interface {
	CreateUser(ctx context.Context, req dto.CreateUser) error
}

type usersService struct {
	repo   ports.UserRepository
	hasher ports.PasswordHasher
}

func NewUsersService(repo ports.UserRepository, hasher ports.PasswordHasher) UsersService {
	return &usersService{repo: repo, hasher: hasher}
}

// CreateUser registers an active user with the default non-admin role.
func (u *usersService) CreateUser(ctx context.Context, req dto.CreateUser) error {
	if err := domain.ValidatePasswordLength(req.Password); err != nil {
		return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "password must not exceed 72 bytes")
	}
	if err := domain.ValidateUsername(strings.TrimSpace(req.Username)); err != nil {
		return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user request")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, err := u.repo.FindByEmailUser(ctx, email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return appErrors.ErrInternal
	}
	if err == nil && existing != nil {
		return emailExistsError()
	}

	hashedPassword, err := u.hasher.Hash(req.Password)
	if err != nil {
		return appErrors.ErrInternal
	}

	user, err := domain.NewUser(0, req.Username, email, constant.RoleUser, true)
	if err != nil {
		return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user request")
	}
	user.PasswordHash = domain.PasswordHash(hashedPassword)

	if err := u.repo.CreateUser(ctx, user); err != nil {
		return mapCreateUserError(err)
	}

	return nil
}

func mapCreateUserError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return emailExistsError()
		case "users_username_key":
			return appErrors.NewAppError(http.StatusConflict, "USERNAME_EXISTS", "Username already registered")
		default:
			return appErrors.NewAppError(http.StatusConflict, "USER_EXISTS", "User already registered")
		}
	}
	return appErrors.ErrInternal
}

func emailExistsError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusConflict, "EMAIL_EXISTS", "Email already registered")
}
