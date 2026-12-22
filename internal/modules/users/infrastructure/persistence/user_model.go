package persistence

import (
	"time"

	"gia-starter-app-V1/internal/modules/users/domain"
)

// UserModel is the GORM persistence model for the users table.
type UserModel struct {
	ID        uint `gorm:"primaryKey"`
	Username  string
	Email     string `gorm:"unique;not null"`
	Password  string
	RoleID    int `gorm:"column:id_role"`
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (UserModel) TableName() string {
	return "users"
}

func ToDomain(m *UserModel) *domain.User {
	if m == nil {
		return nil
	}
	return &domain.User{
		ID:           m.ID,
		Username:     m.Username,
		Email:        m.Email,
		RoleID:       m.RoleID,
		IsActive:     m.IsActive,
		PasswordHash: domain.PasswordHash(m.Password),
	}
}

func ToPersistence(u domain.User) *UserModel {
	return &UserModel{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Password: string(u.PasswordHash),
		RoleID:   u.RoleID,
		IsActive: u.IsActive,
	}
}
