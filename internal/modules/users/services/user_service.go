package services

import (
	"errors"
	"net/http"
	"strings"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/repositories"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UsersService interface {
	CreateUser(req dto.CreateUser) error
}

type usersService struct {
	repo repositories.UsersRepository
}

func NewUsersService(repo repositories.UsersRepository) UsersService {
	return &usersService{repo: repo}
}

// CreateUser registers an active user with the default non-admin role.
func (u *usersService) CreateUser(req dto.CreateUser) error {
	if len([]byte(req.Password)) > 72 {
		return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "password must not exceed 72 bytes")
	}

	username := strings.TrimSpace(req.Username)
	if len([]rune(username)) < 3 || len([]rune(username)) > 100 {
		return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid user request")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, err := u.repo.FindByEmailUser(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return appErrors.ErrInternal
	}
	if err == nil && existing != nil {
		return emailExistsError()
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return appErrors.ErrInternal
	}

	user := domain.Users{
		Username: username,
		Email:    email,
		RoleID:   constant.RoleUser,
		Password: string(hashedPassword),
		IsActive: true,
	}

	if err := u.repo.CreateUser(&user); err != nil {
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
