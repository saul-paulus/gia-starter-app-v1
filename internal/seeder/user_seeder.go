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
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") && !cfg.AllowProduction {
		return errors.New("admin seeding in production requires ALLOW_ADMIN_SEED=true")
	}

	email := strings.ToLower(strings.TrimSpace(cfg.AdminEmail))
	username := strings.TrimSpace(cfg.AdminUsername)
	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return errors.New("SEED_ADMIN_EMAIL must be a valid email address")
	}
	if err := domain.ValidateUsername(username); err != nil {
		return fmt.Errorf("SEED_ADMIN_USERNAME must contain between 3 and 100 characters: %w", err)
	}
	if err := domain.ValidatePasswordLength(cfg.AdminPassword); err != nil || len([]byte(cfg.AdminPassword)) < 12 {
		return errors.New("SEED_ADMIN_PASSWORD must contain between 12 and 72 bytes")
	}

	var existing persistence.UserModel
	err = db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		fmt.Printf("User with email %s already exists, skipping...\n", email)
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to check existing user: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	admin, err := domain.NewUser(0, username, email, constant.RoleAdmin, true)
	if err != nil {
		return fmt.Errorf("invalid admin user: %w", err)
	}
	admin.PasswordHash = domain.PasswordHash(hashedPassword)

	if err := db.WithContext(context.Background()).Create(persistence.ToPersistence(admin)).Error; err != nil {
		return fmt.Errorf("failed to create default user: %w", err)
	}

	fmt.Println("✅ Default admin user created")
	return nil
}
