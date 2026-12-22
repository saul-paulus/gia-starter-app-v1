package persistence

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"gia-starter-app-V1/internal/modules/auth/domain"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)
	return db, mock, sqlDB
}

func TestGormRefreshTokenStoreSaveAndFind(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	store := NewGormRefreshTokenStore(db).(*GormRefreshTokenStore)

	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	expiresAt := now.Add(time.Hour)
	hash := domain.HashRefreshToken("raw-token")

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "refresh_tokens" WHERE expires_at < $1`)).
		WithArgs(now).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "refresh_tokens"`)).
		WithArgs(uint(42), hash, expiresAt, nil, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	require.NoError(t, store.Save(context.Background(), hash, 42, expiresAt))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "refresh_tokens" WHERE token_hash = $1 ORDER BY "refresh_tokens"."id" LIMIT $2`)).
		WithArgs(hash, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "token_hash", "expires_at"}).
			AddRow(1, 42, hash, expiresAt))
	found, err := store.FindByHash(context.Background(), hash)
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, uint(42), found.UserID)
	assert.Nil(t, found.RevokedAt)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormRefreshTokenStoreRotate(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	store := NewGormRefreshTokenStore(db)

	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	expiresAt := now.Add(24 * time.Hour)
	oldHash := domain.HashRefreshToken("old")
	newHash := domain.HashRefreshToken("new")

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "refresh_tokens" SET "revoked_at"=$1 WHERE token_hash = $2 AND user_id = $3 AND revoked_at IS NULL AND expires_at > $4`)).
		WithArgs(now, oldHash, uint(42), now).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "refresh_tokens"`)).
		WithArgs(uint(42), newHash, expiresAt, nil, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectCommit()

	require.NoError(t, store.Rotate(context.Background(), oldHash, newHash, 42, expiresAt, now))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormRefreshTokenStoreRotateRejectsUsedToken(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	store := NewGormRefreshTokenStore(db)

	now := time.Now()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "refresh_tokens" SET "revoked_at"=$1`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	err := store.Rotate(context.Background(), "old", "new", 42, now.Add(time.Hour), now)
	assert.ErrorIs(t, err, domain.ErrRefreshTokenInvalid)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormAccessTokenRevocationStore(t *testing.T) {
	db, mock, sqlDB := setupMockDB(t)
	defer sqlDB.Close()
	store := NewGormAccessTokenRevocationStore(db).(*GormAccessTokenRevocationStore)

	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	expiresAt := now.Add(time.Hour)
	store.now = func() time.Time { return now }

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "revoked_access_tokens" WHERE expires_at < $1`)).
		WithArgs(now).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "revoked_access_tokens"`)).
		WithArgs("jti-1", uint(42), expiresAt, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	require.NoError(t, store.Revoke(context.Background(), "jti-1", 42, expiresAt, now))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "revoked_access_tokens" WHERE jti = $1`)).
		WithArgs("jti-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	revoked, err := store.IsRevoked(context.Background(), "jti-1")
	require.NoError(t, err)
	assert.True(t, revoked)
	assert.NoError(t, mock.ExpectationsWereMet())
}
