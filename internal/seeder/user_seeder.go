package seeder

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/modules/users/domain"
	"gia-starter-app-V1/internal/modules/users/infrastructure/persistence"
	"gia-starter-app-V1/internal/shared/constant"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUser(db *gorm.DB, cfg config.SeedConfig, appEnv string) error {
	if isProduction(appEnv) && !cfg.AllowProduction {
		return errors.New("admin seeding in production requires ALLOW_ADMIN_SEED=true")
	}

	email := normalizeEmail(cfg.AdminEmail)
	username := strings.TrimSpace(cfg.AdminUsername)
	if err := validateSeedCredentials("SEED_ADMIN", email, username, cfg.AdminPassword); err != nil {
		return err
	}

	return createUserIfAbsent(db, username, email, cfg.AdminPassword, constant.RoleAdmin)
}

// SeedSampleUser creates an optional regular user for local development as initial example data.
// It is always skipped in production, even when ALLOW_ADMIN_SEED=true.
func SeedSampleUser(db *gorm.DB, cfg config.SeedConfig, appEnv string) error {
	if isProduction(appEnv) {
		fmt.Println("Skipping sample user seeding in production")
		return nil
	}

	email := normalizeEmail(cfg.SampleUserEmail)
	username := strings.TrimSpace(cfg.SampleUserUsername)
	if email == "" && username == "" && cfg.SampleUserPassword == "" {
		fmt.Println("Sample user seeding skipped (SEED_SAMPLE_USER_* not configured)")
		return nil
	}

	if err := validateSeedCredentials("SEED_SAMPLE_USER", email, username, cfg.SampleUserPassword); err != nil {
		return fmt.Errorf("invalid sample user seed configuration: %w", err)
	}

	return createUserIfAbsent(db, username, email, cfg.SampleUserPassword, constant.RoleUser)
}

func isProduction(appEnv string) bool {
	return strings.EqualFold(strings.TrimSpace(appEnv), "production")
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateSeedCredentials(prefix, email, username, password string) error {
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return fmt.Errorf("%s_EMAIL must be a valid email address", prefix)
	}
	if err := domain.ValidateUsername(username); err != nil {
		return fmt.Errorf("%s_USERNAME must contain between 3 and 100 characters: %w", prefix, err)
	}
	if err := domain.ValidatePasswordLength(password); err != nil || len([]byte(password)) < 12 {
		return fmt.Errorf("%s_PASSWORD must contain between 12 and 72 bytes", prefix)
	}
	return nil
}

func createUserIfAbsent(db *gorm.DB, username, email, password string, roleID int) error {
	var existing persistence.UserModel
	err := db.Unscoped().Where("email = ?", email).First(&existing).Error
	if err == nil {
		fmt.Printf("User with email %s already exists, skipping...\n", email)
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to check existing user: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user, err := domain.NewUser(0, username, email, roleID, true)
	if err != nil {
		return fmt.Errorf("invalid user: %w", err)
	}
	user.PasswordHash = domain.PasswordHash(hashedPassword)

	if err := db.WithContext(context.Background()).Create(persistence.ToPersistence(user)).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	if roleID == constant.RoleAdmin {
		fmt.Println("✅ Default admin user created")
	} else {
		fmt.Println("✅ Sample user created")
	}
	return nil
}
