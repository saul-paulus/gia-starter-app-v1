package persistence

import (
	"context"
	"time"

	"gia-starter-app-V1/internal/modules/auth/domain"
	"gia-starter-app-V1/internal/modules/auth/ports"

	"gorm.io/gorm"
)

type GormRefreshTokenStore struct {
	db  *gorm.DB
	now func() time.Time
}

func NewGormRefreshTokenStore(db *gorm.DB) ports.RefreshTokenStore {
	return &GormRefreshTokenStore{db: db, now: time.Now}
}

func (s *GormRefreshTokenStore) Save(ctx context.Context, tokenHash string, userID uint, expiresAt time.Time) error {
	now := s.now()
	// Opportunistically purge expired rows to keep the table bounded.
	if err := s.db.WithContext(ctx).Where("expires_at < ?", now).Delete(&RefreshTokenModel{}).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Create(&RefreshTokenModel{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}).Error
}

func (s *GormRefreshTokenStore) FindByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var model RefreshTokenModel
	if err := s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&model).Error; err != nil {
		return nil, err
	}
	return toRefreshTokenDomain(&model), nil
}

func (s *GormRefreshTokenStore) Rotate(ctx context.Context, oldHash, newHash string, userID uint, newExpiresAt, now time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&RefreshTokenModel{}).
			Where("token_hash = ? AND user_id = ? AND revoked_at IS NULL AND expires_at > ?", oldHash, userID, now).
			Update("revoked_at", now)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return domain.ErrRefreshTokenInvalid
		}
		return tx.Create(&RefreshTokenModel{
			UserID:    userID,
			TokenHash: newHash,
			ExpiresAt: newExpiresAt,
		}).Error
	})
}

func (s *GormRefreshTokenStore) Revoke(ctx context.Context, tokenHash string, now time.Time) error {
	return s.db.WithContext(ctx).Model(&RefreshTokenModel{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", now).Error
}

var _ ports.RefreshTokenStore = (*GormRefreshTokenStore)(nil)
