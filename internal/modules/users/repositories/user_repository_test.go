package repositories

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"gia-starter-app-V1/internal/modules/users/domain"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
					WithArgs("saul", "saul@mail.com", "hashed_password", 1, false, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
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
	const findQuery = `SELECT * FROM "users" WHERE email = $1 ORDER BY "users"."id" LIMIT $2`

	tests := []struct {
		name     string
		email    string
		setup    func(mock sqlmock.Sqlmock)
		wantErr  bool
		wantUser *domain.User
	}{
		{
			name:  "success - user ditemukan",
			email: "saul@mail.com",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "username", "email", "password", "id_role", "is_active"}).
					AddRow(1, "saul", "saul@mail.com", "hashed_password", 1, true)
				mock.ExpectQuery(regexp.QuoteMeta(findQuery)).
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
				mock.ExpectQuery(regexp.QuoteMeta(findQuery)).
					WithArgs("notfound@mail.com", 1).
					WillReturnError(gorm.ErrRecordNotFound)
			},
			wantErr: true,
		},
		{
			name:  "error - database error",
			email: "saul@mail.com",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(findQuery)).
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
