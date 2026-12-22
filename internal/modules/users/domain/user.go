package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	ID           uint
	Username     string
	Email        string
	RoleID       int
	IsActive     bool
	PasswordHash PasswordHash
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type PasswordHash string

func NewUser(id uint, username, email string, roleID int, isActive bool) (User, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	if err := ValidateUsername(username); err != nil {
		return User{}, err
	}
	if err := ValidateEmail(email); err != nil {
		return User{}, err
	}
	if roleID == 0 {
		return User{}, fmt.Errorf("role is required")
	}

	return User{
		ID:       id,
		Username: username,
		Email:    email,
		RoleID:   roleID,
		IsActive: isActive,
	}, nil
}

func ValidateUsername(username string) error {
	count := utf8.RuneCountInString(username)
	if count < 3 || count > 100 {
		return fmt.Errorf("username must contain between 3 and 100 characters")
	}
	return nil
}

func ValidateEmail(email string) error {
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return fmt.Errorf("email must be a valid address")
	}
	return nil
}

func ValidatePasswordLength(password string) error {
	if len([]byte(password)) > 72 {
		return fmt.Errorf("password must not exceed 72 bytes")
	}
	return nil
}
