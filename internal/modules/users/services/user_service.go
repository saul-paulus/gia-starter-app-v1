package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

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
	GetUser(ctx context.Context, id uint) (*dto.UserResponse, error)
	ListUsers(ctx context.Context) ([]dto.UserResponse, error)
	UpdateUser(ctx context.Context, actingUserID, id uint, req dto.UpdateUser) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, actingUserID, id uint) error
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
		return validationError("password must not exceed 72 bytes")
	}
	if err := domain.ValidateUsername(strings.TrimSpace(req.Username)); err != nil {
		return validationError("invalid user request")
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
		return validationError("invalid user request")
	}
	user.PasswordHash = domain.PasswordHash(hashedPassword)

	if err := u.repo.CreateUser(ctx, user); err != nil {
		return mapUserConflictError(err)
	}

	return nil
}

func (u *usersService) GetUser(ctx context.Context, id uint) (*dto.UserResponse, error) {
	user, err := u.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, appErrors.ErrNotFound
	}
	if err != nil || user == nil || user.ID == 0 {
		return nil, appErrors.ErrInternal
	}
	res := dto.FromDomain(*user)
	return &res, nil
}

func (u *usersService) ListUsers(ctx context.Context) ([]dto.UserResponse, error) {
	users, err := u.repo.FindAll(ctx)
	if err != nil {
		return nil, appErrors.ErrInternal
	}
	res := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		res = append(res, dto.FromDomain(user))
	}
	return res, nil
}

func (u *usersService) UpdateUser(ctx context.Context, actingUserID, id uint, req dto.UpdateUser) (*dto.UserResponse, error) {
	if actingUserID == 0 {
		return nil, appErrors.ErrUnauthorized
	}
	if id == actingUserID && ((req.IsActive != nil && !*req.IsActive) || (req.RoleID != nil && *req.RoleID != constant.RoleAdmin)) {
		return nil, appErrors.NewAppError(http.StatusForbidden, "FORBIDDEN", "cannot deactivate or demote your own admin account")
	}

	current, err := u.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, appErrors.ErrNotFound
	}
	if err != nil || current == nil || current.ID == 0 {
		return nil, appErrors.ErrInternal
	}

	username := current.Username
	email := current.Email
	roleID := current.RoleID
	isActive := current.IsActive
	passwordHash := current.PasswordHash

	if req.Username != nil {
		username = strings.TrimSpace(*req.Username)
		if err := domain.ValidateUsername(username); err != nil {
			return nil, validationError("invalid user request")
		}
	}
	if req.Email != nil {
		email = strings.ToLower(strings.TrimSpace(*req.Email))
		if err := domain.ValidateEmail(email); err != nil {
			return nil, validationError("invalid user request")
		}
		existing, err := u.repo.FindByEmailUser(ctx, email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, appErrors.ErrInternal
		}
		if err == nil && existing != nil && existing.ID != id {
			return nil, emailExistsError()
		}
	}
	if req.RoleID != nil {
		if *req.RoleID != constant.RoleAdmin && *req.RoleID != constant.RoleUser {
			return nil, validationError("invalid role")
		}
		roleID = *req.RoleID
	}
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	if req.Password != nil {
		if err := domain.ValidatePasswordLength(*req.Password); err != nil {
			return nil, validationError("password must not exceed 72 bytes")
		}
		hashed, err := u.hasher.Hash(*req.Password)
		if err != nil {
			return nil, appErrors.ErrInternal
		}
		passwordHash = domain.PasswordHash(hashed)
	}

	updated, err := domain.NewUser(id, username, email, roleID, isActive)
	if err != nil {
		return nil, validationError("invalid user request")
	}
	updated.PasswordHash = passwordHash
	updated.CreatedAt = current.CreatedAt
	updated.UpdatedAt = time.Now()

	if err := u.repo.UpdateUser(ctx, updated); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, appErrors.ErrNotFound
		}
		return nil, mapUserConflictError(err)
	}

	res := dto.FromDomain(updated)
	return &res, nil
}

func (u *usersService) DeleteUser(ctx context.Context, actingUserID, id uint) error {
	if actingUserID == 0 {
		return appErrors.ErrUnauthorized
	}
	if id == actingUserID {
		return appErrors.NewAppError(http.StatusForbidden, "FORBIDDEN", "cannot delete your own admin account")
	}
	if _, err := u.GetUser(ctx, id); err != nil {
		return err
	}
	if err := u.repo.DeleteUser(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return appErrors.ErrNotFound
		}
		return appErrors.ErrInternal
	}
	return nil
}

func mapUserConflictError(err error) error {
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

func validationError(message string) *appErrors.AppError {
	return appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", message)
}

func emailExistsError() *appErrors.AppError {
	return appErrors.NewAppError(http.StatusConflict, "EMAIL_EXISTS", "Email already registered")
}
