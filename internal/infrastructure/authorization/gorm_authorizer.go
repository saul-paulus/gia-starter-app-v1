package authorization

import (
	"context"
	"errors"

	appErrors "gia-starter-app-V1/internal/shared/errors"

	"gorm.io/gorm"
)

type GormUserAuthorizer struct {
	db *gorm.DB
}

func NewGormUserAuthorizer(db *gorm.DB) *GormUserAuthorizer {
	return &GormUserAuthorizer{db: db}
}

func (a *GormUserAuthorizer) Authorize(ctx context.Context, userID uint, allowedRoles ...int) (int, error) {
	allowed := make(map[int]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}

	var user struct {
		RoleID   int  `gorm:"column:id_role"`
		IsActive bool `gorm:"column:is_active"`
	}
	err := a.db.WithContext(ctx).
		Table("users").
		Select("id_role", "is_active").
		Where("id = ?", userID).
		Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, appErrors.ErrUnauthorized
	}
	if err != nil {
		return 0, appErrors.ErrInternal
	}
	if !user.IsActive {
		return 0, appErrors.ErrForbidden
	}
	if _, ok := allowed[user.RoleID]; !ok {
		return 0, appErrors.ErrForbidden
	}
	return user.RoleID, nil
}
