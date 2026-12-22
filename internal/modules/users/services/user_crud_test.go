package services

import (
	"context"
	"net/http"
	"testing"
	"time"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/dto"
	"gia-starter-app-V1/internal/modules/users/ports"
	"gia-starter-app-V1/internal/modules/users/repositories/mocks"
	"gia-starter-app-V1/internal/shared/constant"
	appErrors "gia-starter-app-V1/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var pgErrUniqueUsername = pgconn.PgError{Code: "23505", ConstraintName: "users_username_key"}

func existingUser() domain.User {
	return domain.User{
		ID: 7, Username: "john_doe", Email: "john@example.com",
		RoleID: constant.RoleUser, IsActive: true, PasswordHash: "old-hash",
		CreatedAt: time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC),
	}
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func boolPtr(b bool) *bool    { return &b }

func TestGetUser(t *testing.T) {
	svc := NewUsersService(&mocks.UsersRepositoryMock{
		FindByIDFunc: func(_ context.Context, id uint) (*domain.User, error) {
			assert.Equal(t, uint(7), id)
			u := existingUser()
			return &u, nil
		},
	}, &stubHasher{})

	res, err := svc.GetUser(context.Background(), 7)
	require.NoError(t, err)
	assert.Equal(t, uint(7), res.ID)
	assert.Equal(t, "john@example.com", res.Email)
	assert.Equal(t, "john_doe", res.Username)
	assert.Equal(t, constant.RoleUser, res.RoleID)
	assert.True(t, res.IsActive)

	notFound := NewUsersService(&mocks.UsersRepositoryMock{
		FindByIDFunc: func(context.Context, uint) (*domain.User, error) { return nil, ports.ErrNotFound },
	}, &stubHasher{})
	_, err = notFound.GetUser(context.Background(), 99)
	assert.ErrorIs(t, err, appErrors.ErrNotFound)
}

func TestListUsers(t *testing.T) {
	one, two := existingUser(), existingUser()
	two.ID, two.Username, two.Email = 8, "rio", "rio@example.com"
	svc := NewUsersService(&mocks.UsersRepositoryMock{
		FindAllFunc: func(context.Context) ([]domain.User, error) {
			return []domain.User{one, two}, nil
		},
	}, &stubHasher{})

	res, err := svc.ListUsers(context.Background())
	require.NoError(t, err)
	require.Len(t, res, 2)
	assert.Equal(t, "john_doe", res[0].Username)
	assert.Equal(t, "rio", res[1].Username)
}

func TestUpdateUserPartial(t *testing.T) {
	var updated domain.User
	current := existingUser()
	hasher := &stubHasher{hash: "new-hash"}
	svc := NewUsersService(&mocks.UsersRepositoryMock{
		FindByIDFunc: func(context.Context, uint) (*domain.User, error) {
			copyUser := current
			return &copyUser, nil
		},
		UpdateUserFunc: func(_ context.Context, user domain.User) error {
			updated = user
			return nil
		},
	}, hasher)

	res, err := svc.UpdateUser(context.Background(), 1, 7, dto.UpdateUser{
		Username: strPtr("  new_name  "),
		Password: strPtr("newsecretpassword"),
		IsActive: boolPtr(false),
	})
	require.NoError(t, err)
	assert.Equal(t, "new_name", updated.Username)
	assert.Equal(t, "john@example.com", updated.Email)
	assert.Equal(t, domain.PasswordHash("new-hash"), updated.PasswordHash)
	assert.False(t, updated.IsActive)
	assert.Equal(t, constant.RoleUser, updated.RoleID)
	assert.Equal(t, current.CreatedAt, updated.CreatedAt)
	assert.Equal(t, "new_name", res.Username)
	assert.Equal(t, current.CreatedAt, res.CreatedAt)
	assert.False(t, res.UpdatedAt.IsZero())
	assert.Equal(t, updated.UpdatedAt, res.UpdatedAt)
	assert.Equal(t, "newsecretpassword", hasher.input)
}

func TestUpdateUserGuardsAndConflicts(t *testing.T) {
	tests := []struct {
		name       string
		actingID   uint
		targetID   uint
		req        dto.UpdateUser
		findByID   func(context.Context, uint) (*domain.User, error)
		findByMail func(context.Context, string) (*domain.User, error)
		update     func(context.Context, domain.User) error
		wantStatus int
		wantCode   string
	}{
		{
			name: "self deactivation forbidden", actingID: 1, targetID: 1,
			req:        dto.UpdateUser{IsActive: boolPtr(false)},
			wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN",
		},
		{
			name: "self demotion forbidden", actingID: 1, targetID: 1,
			req:        dto.UpdateUser{RoleID: intPtr(constant.RoleUser)},
			wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN",
		},
		{
			name: "target not found", actingID: 1, targetID: 99,
			findByID:   func(context.Context, uint) (*domain.User, error) { return nil, ports.ErrNotFound },
			wantStatus: http.StatusNotFound, wantCode: appErrors.ErrNotFound.Code,
		},
		{
			name: "duplicate email", actingID: 1, targetID: 7,
			req: dto.UpdateUser{Email: strPtr("taken@example.com")},
			findByID: func(context.Context, uint) (*domain.User, error) {
				u := existingUser()
				return &u, nil
			},
			findByMail: func(context.Context, string) (*domain.User, error) {
				return &domain.User{ID: 9}, nil
			},
			wantStatus: http.StatusConflict, wantCode: "EMAIL_EXISTS",
		},
		{
			name: "invalid role", actingID: 1, targetID: 7,
			req: dto.UpdateUser{RoleID: intPtr(99)},
			findByID: func(context.Context, uint) (*domain.User, error) {
				u := existingUser()
				return &u, nil
			},
			wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR",
		},
		{
			name: "concurrent duplicate username", actingID: 1, targetID: 7,
			req: dto.UpdateUser{Username: strPtr("taken")},
			findByID: func(context.Context, uint) (*domain.User, error) {
				u := existingUser()
				return &u, nil
			},
			update: func(context.Context, domain.User) error {
				return &pgErrUniqueUsername
			},
			wantStatus: http.StatusConflict, wantCode: "USERNAME_EXISTS",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewUsersService(&mocks.UsersRepositoryMock{
				FindByIDFunc:        tc.findByID,
				FindByEmailUserFunc: tc.findByMail,
				UpdateUserFunc:      tc.update,
			}, &stubHasher{})
			_, err := svc.UpdateUser(context.Background(), tc.actingID, tc.targetID, tc.req)
			require.Error(t, err)
			appErr, ok := err.(*appErrors.AppError)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, appErr.Status)
			assert.Equal(t, tc.wantCode, appErr.Code)
		})
	}
}

func TestDeleteUser(t *testing.T) {
	current := existingUser()
	svc := NewUsersService(&mocks.UsersRepositoryMock{
		FindByIDFunc: func(context.Context, uint) (*domain.User, error) {
			copyUser := current
			return &copyUser, nil
		},
		DeleteUserFunc: func(_ context.Context, id uint) error {
			assert.Equal(t, uint(7), id)
			return nil
		},
	}, &stubHasher{})

	require.NoError(t, svc.DeleteUser(context.Background(), 1, 7))

	err := svc.DeleteUser(context.Background(), 7, 7)
	require.Error(t, err)
	appErr, ok := err.(*appErrors.AppError)
	require.True(t, ok)
	assert.Equal(t, http.StatusForbidden, appErr.Status)
	assert.Equal(t, "FORBIDDEN", appErr.Code)

	notFound := NewUsersService(&mocks.UsersRepositoryMock{
		FindByIDFunc: func(context.Context, uint) (*domain.User, error) { return nil, ports.ErrNotFound },
	}, &stubHasher{})
	assert.ErrorIs(t, notFound.DeleteUser(context.Background(), 1, 99), appErrors.ErrNotFound)
}
