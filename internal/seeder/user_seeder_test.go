package seeder

import (
	"regexp"
	"testing"

	"gia-starter-app-V1/internal/infrastructure/config"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func validSeedConfig() config.SeedConfig {
	return config.SeedConfig{
		AdminEmail:    "admin@example.com",
		AdminUsername: "Administrator",
		AdminPassword: "a-secure-admin-password",
	}
}

func validSampleSeedConfig() config.SeedConfig {
	return config.SeedConfig{
		SampleUserEmail:    "sample@example.com",
		SampleUserUsername: "SampleUser",
		SampleUserPassword: "a-secure-sample-password",
	}
}

func TestSeedUserRejectsUnsafeConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		appEnv string
		config func() config.SeedConfig
	}{
		{
			name:   "production requires explicit opt in",
			appEnv: "production",
			config: validSeedConfig,
		},
		{
			name:   "invalid email",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validSeedConfig()
				cfg.AdminEmail = "not-an-email"
				return cfg
			},
		},
		{
			name:   "short username",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validSeedConfig()
				cfg.AdminUsername = "ab"
				return cfg
			},
		},
		{
			name:   "weak password",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validSeedConfig()
				cfg.AdminPassword = "short"
				return cfg
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := SeedUser(nil, tc.config(), tc.appEnv)
			assert.Error(t, err)
		})
	}
}

func TestSeedSampleUserRejectsUnsafeConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		config func() config.SeedConfig
	}{
		{
			name: "invalid email",
			config: func() config.SeedConfig {
				cfg := validSampleSeedConfig()
				cfg.SampleUserEmail = "not-an-email"
				return cfg
			},
		},
		{
			name: "short username",
			config: func() config.SeedConfig {
				cfg := validSampleSeedConfig()
				cfg.SampleUserUsername = "ab"
				return cfg
			},
		},
		{
			name: "weak password",
			config: func() config.SeedConfig {
				cfg := validSampleSeedConfig()
				cfg.SampleUserPassword = "short"
				return cfg
			},
		},
		{
			name: "partial configuration",
			config: func() config.SeedConfig {
				cfg := validSampleSeedConfig()
				cfg.SampleUserPassword = ""
				return cfg
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := SeedSampleUser(nil, tc.config(), "development")
			assert.Error(t, err)
		})
	}
}

func TestSeedSampleUserSkipsProductionAndUnconfigured(t *testing.T) {
	cfg := validSampleSeedConfig()
	cfg.AllowProduction = true

	assert.NoError(t, SeedSampleUser(nil, cfg, "production"))
	assert.NoError(t, SeedSampleUser(nil, config.SeedConfig{}, "development"))
}

func TestSeedSampleUserCreatesUserAndIsIdempotent(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	cfg := validSampleSeedConfig()
	findQuery := regexp.QuoteMeta(`SELECT * FROM "users" WHERE email = $1 ORDER BY "users"."id" LIMIT $2`)

	mock.ExpectQuery(findQuery).WithArgs(cfg.SampleUserEmail, 1).
		WillReturnError(gorm.ErrRecordNotFound)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WithArgs(cfg.SampleUserUsername, cfg.SampleUserEmail, sqlmock.AnyArg(), 2, true, sqlmock.AnyArg(), sqlmock.AnyArg(), nil).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectCommit()

	require.NoError(t, SeedSampleUser(db, cfg, "development"))

	// Second run: email already exists -> skipped.
	mock.ExpectQuery(findQuery).WithArgs(cfg.SampleUserEmail, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password", "id_role", "is_active"}).
			AddRow(2, cfg.SampleUserUsername, cfg.SampleUserEmail, "hash", 2, true))

	require.NoError(t, SeedSampleUser(db, cfg, "development"))
	assert.NoError(t, mock.ExpectationsWereMet())
}
