package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Seed     SeedConfig     `mapstructure:"seed"`
}

type AppConfig struct {
	Name           string `mapstructure:"name"`
	Port           int    `mapstructure:"port"`
	Env            string `mapstructure:"env"`
	SwaggerEnabled bool   `mapstructure:"swagger_enabled"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

type AuthConfig struct {
	JWTSecret              string `mapstructure:"jwt_secret"`
	TokenTTLMinutes        int    `mapstructure:"token_ttl_minutes"`
	RefreshTokenTTLMinutes int    `mapstructure:"refresh_token_ttl_minutes"`
	LoginRateLimit         int    `mapstructure:"login_rate_limit"`
	LoginRateWindowSeconds int    `mapstructure:"login_rate_window_seconds"`
}

type SeedConfig struct {
	AdminEmail         string `mapstructure:"admin_email"`
	AdminUsername      string `mapstructure:"admin_username"`
	AdminPassword      string `mapstructure:"admin_password"`
	AllowProduction    bool   `mapstructure:"allow_production"`
	SampleUserEmail    string `mapstructure:"sample_user_email"`
	SampleUserUsername string `mapstructure:"sample_user_username"`
	SampleUserPassword string `mapstructure:"sample_user_password"`
}

var GlobalConfig *Config

// findFile searches for a file in the current directory and its parent directories.
// It returns the absolute path to the file if found, otherwise an empty string.
func findFile(filename string) string {
	currentDir, err := os.Getwd()
	if err != nil {
		log.Printf("Error getting current working directory: %v", err)
		return ""
	}

	for {
		filePath := filepath.Join(currentDir, filename)
		if _, err := os.Stat(filePath); err == nil {
			return filePath
		}

		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			break
		}
		currentDir = parentDir
	}
	return ""
}

// LoadConfig loads the configuration from YAML, .env, and environment variables.
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.SetDefault("app.port", 8081)
	v.SetDefault("app.env", "development")
	v.SetDefault("auth.token_ttl_minutes", 60)

	foundConfigPath := findFile(configPath)
	if foundConfigPath == "" {
		return nil, fmt.Errorf("configuration file %s not found", configPath)
	}
	v.SetConfigFile(foundConfigPath)
	log.Printf("Configuration found at %s", foundConfigPath)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read configuration file: %w", err)
	}

	foundEnvPath := findFile(".env")
	if foundEnvPath == "" {
		log.Printf("Note: .env file not found in current or parent directories")
	} else {
		v.SetConfigFile(foundEnvPath)
		v.SetConfigType("env")
		if err := v.MergeInConfig(); err != nil {
			return nil, fmt.Errorf("merge .env file: %w", err)
		}
		log.Printf(".env file loaded from %s", foundEnvPath)
	}

	setStringEnv(v, "DB_HOST", "database.host")
	if err := setIntEnv(v, "DB_PORT", "database.port"); err != nil {
		return nil, err
	}
	setStringEnv(v, "DB_USER", "database.user")
	setStringEnv(v, "DB_PASSWORD", "database.password")
	setStringEnv(v, "DB_NAME", "database.dbname")
	setStringEnv(v, "DB_SSLMODE", "database.sslmode")
	setStringEnv(v, "APP_NAME", "app.name")
	if err := setIntEnv(v, "APP_PORT", "app.port"); err != nil {
		return nil, err
	}
	setStringEnv(v, "APP_ENV", "app.env")
	if value := v.GetString("SWAGGER_ENABLED"); value != "" {
		v.Set("app.swagger_enabled", v.GetBool("SWAGGER_ENABLED"))
	}
	setStringEnv(v, "JWT_SECRET", "auth.jwt_secret")
	if err := setIntEnv(v, "JWT_TTL_MINUTES", "auth.token_ttl_minutes"); err != nil {
		return nil, err
	}
	if err := setIntEnv(v, "REFRESH_TOKEN_TTL_MINUTES", "auth.refresh_token_ttl_minutes"); err != nil {
		return nil, err
	}
	if err := setIntEnv(v, "LOGIN_RATE_LIMIT", "auth.login_rate_limit"); err != nil {
		return nil, err
	}
	if err := setIntEnv(v, "LOGIN_RATE_WINDOW_SECONDS", "auth.login_rate_window_seconds"); err != nil {
		return nil, err
	}
	setStringEnv(v, "SEED_ADMIN_EMAIL", "seed.admin_email")
	setStringEnv(v, "SEED_ADMIN_USERNAME", "seed.admin_username")
	setStringEnv(v, "SEED_ADMIN_PASSWORD", "seed.admin_password")
	setStringEnv(v, "SEED_SAMPLE_USER_EMAIL", "seed.sample_user_email")
	setStringEnv(v, "SEED_SAMPLE_USER_USERNAME", "seed.sample_user_username")
	setStringEnv(v, "SEED_SAMPLE_USER_PASSWORD", "seed.sample_user_password")
	if value := v.GetString("ALLOW_ADMIN_SEED"); value != "" {
		v.Set("seed.allow_production", v.GetBool("ALLOW_ADMIN_SEED"))
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	GlobalConfig = &config
	return GlobalConfig, nil
}

func setStringEnv(v *viper.Viper, envKey, configKey string) {
	if value := v.GetString(envKey); value != "" {
		v.Set(configKey, value)
	}
}

func setIntEnv(v *viper.Viper, envKey, configKey string) error {
	rawValue := strings.TrimSpace(v.GetString(envKey))
	if rawValue == "" {
		return nil
	}
	value, err := strconv.Atoi(rawValue)
	if err != nil {
		return fmt.Errorf("%s must be a valid integer: %w", envKey, err)
	}
	v.Set(configKey, value)
	return nil
}
