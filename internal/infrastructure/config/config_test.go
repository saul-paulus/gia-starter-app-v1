package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigMapsApplicationAuthAndSeedEnvironment(t *testing.T) {
	t.Setenv("APP_NAME", "Test App")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("APP_ENV", "testing")
	t.Setenv("SWAGGER_ENABLED", "false")
	t.Setenv("JWT_SECRET", "test-secret-with-at-least-32-bytes")
	t.Setenv("JWT_TTL_MINUTES", "15")
	t.Setenv("REFRESH_TOKEN_TTL_MINUTES", "43200")
	t.Setenv("LOGIN_RATE_LIMIT", "5")
	t.Setenv("LOGIN_RATE_WINDOW_SECONDS", "120")
	t.Setenv("SEED_ADMIN_EMAIL", "ADMIN@EXAMPLE.COM")
	t.Setenv("SEED_ADMIN_USERNAME", "Test Admin")
	t.Setenv("SEED_ADMIN_PASSWORD", "test-admin-password")
	t.Setenv("SEED_SAMPLE_USER_EMAIL", "sample@example.com")
	t.Setenv("SEED_SAMPLE_USER_USERNAME", "SampleUser")
	t.Setenv("SEED_SAMPLE_USER_PASSWORD", "test-sample-password")
	t.Setenv("ALLOW_ADMIN_SEED", "true")

	cfg, err := LoadConfig("configs/config.yaml")
	require.NoError(t, err)
	assert.Equal(t, "Test App", cfg.App.Name)
	assert.Equal(t, 9090, cfg.App.Port)
	assert.Equal(t, "testing", cfg.App.Env)
	assert.False(t, cfg.App.SwaggerEnabled)
	assert.Equal(t, "test-secret-with-at-least-32-bytes", cfg.Auth.JWTSecret)
	assert.Equal(t, 15, cfg.Auth.TokenTTLMinutes)
	assert.Equal(t, 43200, cfg.Auth.RefreshTokenTTLMinutes)
	assert.Equal(t, 5, cfg.Auth.LoginRateLimit)
	assert.Equal(t, 120, cfg.Auth.LoginRateWindowSeconds)
	assert.Equal(t, "ADMIN@EXAMPLE.COM", cfg.Seed.AdminEmail)
	assert.Equal(t, "Test Admin", cfg.Seed.AdminUsername)
	assert.Equal(t, "test-admin-password", cfg.Seed.AdminPassword)
	assert.Equal(t, "sample@example.com", cfg.Seed.SampleUserEmail)
	assert.Equal(t, "SampleUser", cfg.Seed.SampleUserUsername)
	assert.Equal(t, "test-sample-password", cfg.Seed.SampleUserPassword)
	assert.True(t, cfg.Seed.AllowProduction)
}

func TestLoadConfigRejectsMalformedInteger(t *testing.T) {
	t.Setenv("JWT_TTL_MINUTES", "not-a-number")

	cfg, err := LoadConfig("configs/config.yaml")
	assert.Error(t, err)
	assert.Nil(t, cfg)
}

func TestLoadConfigPreservesZeroTTL(t *testing.T) {
	t.Setenv("JWT_TTL_MINUTES", "0")

	cfg, err := LoadConfig("configs/config.yaml")
	require.NoError(t, err)
	assert.Zero(t, cfg.Auth.TokenTTLMinutes)
}

func TestLoadConfigRequiresYAMLFile(t *testing.T) {
	cfg, err := LoadConfig("configs/file-that-does-not-exist.yaml")
	assert.Error(t, err)
	assert.Nil(t, cfg)
}
