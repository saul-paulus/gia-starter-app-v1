package persistence

import (
	"gia-starter-app-V1/internal/modules/auth/domain"

	"gorm.io/gorm"
)

// AccountModel is the GORM persistence model for the users table.
type AccountModel struct {
	ID        uint
	Email     string
	Password  string
	RoleID    int `gorm:"column:id_role"`
	IsActive  bool
	DeletedAt gorm.DeletedAt
}

func (AccountModel) TableName() string {
	return "users"
}

func ToDomain(m *AccountModel) *domain.AuthAccount {
	if m == nil {
		return nil
	}
	return &domain.AuthAccount{
		ID:           m.ID,
		Email:        m.Email,
		PasswordHash: m.Password,
		RoleID:       m.RoleID,
		IsActive:     m.IsActive,
	}
}
