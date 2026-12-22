package seeder

import (
	"testing"

	"gia-starter-app-V1/internal/infrastructure/config"

	"github.com/stretchr/testify/assert"
)

func TestSeedUserRejectsUnsafeConfiguration(t *testing.T) {
	validConfig := func() config.SeedConfig {
		return config.SeedConfig{
			AdminEmail:    "admin@example.com",
			AdminUsername: "Administrator",
			AdminPassword: "a-secure-admin-password",
		}
	}

	tests := []struct {
		name   string
		appEnv string
		config func() config.SeedConfig
	}{
		{
			name:   "production requires explicit opt in",
			appEnv: "production",
			config: validConfig,
		},
		{
			name:   "invalid email",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validConfig()
				cfg.AdminEmail = "not-an-email"
				return cfg
			},
		},
		{
			name:   "short username",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validConfig()
				cfg.AdminUsername = "ab"
				return cfg
			},
		},
		{
			name:   "weak password",
			appEnv: "development",
			config: func() config.SeedConfig {
				cfg := validConfig()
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
