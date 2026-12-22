package persistence

import (
	"time"

	"gia-starter-app-V1/internal/modules/users/domain"

	"gorm.io/gorm"
)

// UserModel maps the real "users" table (including deleted_at for soft deletes).
type UserModel struct {
	ID        uint           `gorm:"primaryKey"`
	Username  string         `gorm:"size:100;not null;unique"`
	Email     string         `gorm:"size:150;unique;not null"`
	Password  string         `gorm:"size:255;not null"`
	RoleID    int            `gorm:"column:id_role;not null"`
	IsActive  bool           `gorm:"default:true"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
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
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func ToPersistence(u domain.User) *UserModel {
	return &UserModel{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Password:  string(u.PasswordHash),
		RoleID:    u.RoleID,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
