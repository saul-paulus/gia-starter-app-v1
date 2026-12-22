package repositories

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/ports"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	findByEmailQuery = `SELECT * FROM "users" WHERE email = $1 AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT $2`
	findByIDQuery    = `SELECT * FROM "users" WHERE id = $1 AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT $2`
	findAllQuery     = `SELECT * FROM "users" WHERE "users"."deleted_at" IS NULL ORDER BY id ASC`
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err, "gagal membuat sqlmock")

	dialector := postgres.New(postgres.Config{Conn: sqlDB})
	db, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err, "gagal membuka koneksi GORM dengan sqlmock")

	return db, mock, sqlDB
}

func expectInsertUser(mock sqlmock.Sqlmock, username, email, password string, roleID int) {
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WithArgs(username, email, password, roleID, true, sqlmock.AnyArg(), sqlmock.AnyArg(), nil).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name    string
		user    domain.User
		setup   func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success - user berhasil diinsert",
			user: domain.User{Username: "saul", Email: "saul@mail.com", PasswordHash: "hashed_password", RoleID: 1},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				expectInsertUser(mock, "saul", "saul@mail.com", "hashed_password", 1)
				mock.ExpectCommit()
			},
			wantErr: false,
		},
		{
			name: "error - insert gagal karena DB error",
			user: domain.User{Username: "saul", Email: "saul@mail.com", PasswordHash: "hashed_password", RoleID: 1},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).WillReturnError(sql.ErrConnDone)
				mock.ExpectRollback()
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, sqlDB := setupMockDB(t)
			defer sqlDB.Close()

			tc.setup(mock)

			repo := NewUsersRepository(db)
			err := repo.CreateUser(context.Background(), tc.user)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestFindByEmailUser(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		setup     func(mock sqlmock.Sqlmock)
		wantErr   bool
		wantErrIs error
		wantUser  *domain.User
	}{
		{
			name:  "success - user ditemukan",
			email: "saul@mail.com",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "username", "email", "password", "id_role", "is_active"}).
					AddRow(1, "saul", "saul@mail.com", "hashed_password", 1, true)
				mock.ExpectQuery(regexp.QuoteMeta(findByEmailQuery)).
					WithArgs("saul@mail.com", 1).
					WillReturnRows(rows)
			},
			wantErr: false,
			wantUser: &domain.User{
				ID: 1, Username: "saul", Email: "saul@mail.com",
				PasswordHash: "hashed_password", RoleID: 1, IsActive: true,
			},
		},
		{
			name:  "error - user tidak ditemukan (record not found)",
			email: "notfound@mail.com",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(findByEmailQuery)).
					WithArgs("notfound@mail.com", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantErr:   true,
			wantErrIs: ports.ErrNotFound,
		},
		{
			name:  "error - database error",
			email: "saul@mail.com",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(findByEmailQuery)).
					WithArgs("saul@mail.com", 1).
					WillReturnError(sql.ErrConnDone)
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, sqlDB := setupMockDB(t)
			defer sqlDB.Close()

			tc.setup(mock)

			repo := NewUsersRepository(db)
			user, err := repo.FindByEmailUser(context.Background(), tc.email)

			if tc.wantErr {
				assert.Error(t, err)
				if tc.wantErrIs != nil {
					assert.ErrorIs(t, err, tc.wantErrIs)
				}
				assert.Nil(t, user)
			} else {
				require.NoError(t, err)
				require.NotNil(t, user)
				assert.Equal(t, tc.wantUser.ID, user.ID)
				assert.Equal(t, tc.wantUser.Email, user.Email)
				assert.Equal(t, tc.wantUser.Username, user.Username)
				assert.Equal(t, tc.wantUser.RoleID, user.RoleID)
				assert.Equal(t, tc.wantUser.IsActive, user.IsActive)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestFindByIDAndFindAll(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	repo := NewUsersRepository(db)

	mock.ExpectQuery(regexp.QuoteMeta(findByIDQuery)).WithArgs(uint(1), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "id_role", "is_active"}).
			AddRow(1, "saul", "saul@mail.com", "hash", 1, true))
	user, err := repo.FindByID(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, "saul", user.Username)

	mock.ExpectQuery(regexp.QuoteMeta(findAllQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "id_role", "is_active"}).
			AddRow(1, "saul", "saul@mail.com", "hash", 1, true).
			AddRow(2, "rio", "rio@mail.com", "hash2", 2, false))
	users, err := repo.FindAll(context.Background())
	require.NoError(t, err)
	require.Len(t, users, 2)
	assert.Equal(t, "rio", users[1].Username)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateUser(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	repo := NewUsersRepository(db)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("new@mail.com", 2, false, "new-hash", sqlmock.AnyArg(), "new-name", uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repo.UpdateUser(context.Background(), domain.User{
		ID: 1, Username: "new-name", Email: "new@mail.com",
		PasswordHash: "new-hash", RoleID: 2, IsActive: false,
	})
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateUserNotFound(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	repo := NewUsersRepository(db)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	err := repo.UpdateUser(context.Background(), domain.User{ID: 99, Username: "x", Email: "x@y.com", RoleID: 2})
	assert.ErrorIs(t, err, ports.ErrNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteUserSoftDelete(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	repo := NewUsersRepository(db)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET "deleted_at"=$1 WHERE id = $2 AND "users"."deleted_at" IS NULL`)).
		WithArgs(sqlmock.AnyArg(), uint(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	require.NoError(t, repo.DeleteUser(context.Background(), 2))
	assert.NoError(t, mock.ExpectationsWereMet())
}
