package seeder

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"gia-starter-app-V1/internal/infrastructure/config"
	"gia-starter-app-V1/internal/modules/users/domain"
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
	if len(username) < 3 || len(username) > 100 {
		return errors.New("SEED_ADMIN_USERNAME must contain between 3 and 100 characters")
	}
	if len([]byte(cfg.AdminPassword)) < 12 || len([]byte(cfg.AdminPassword)) > 72 {
		return errors.New("SEED_ADMIN_PASSWORD must contain between 12 and 72 bytes")
	}

	var user domain.Users
	err = db.Where("email = ?", email).First(&user).Error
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

	newUser := domain.Users{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
		RoleID:   constant.RoleAdmin,
		IsActive: true,
	}

	if err := db.Create(&newUser).Error; err != nil {
		return fmt.Errorf("failed to create default user: %w", err)
	}

	fmt.Println("✅ Default admin user created")
	return nil
}
