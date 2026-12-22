package persistence

import (
	"context"
	"time"

	"gia-starter-app-V1/internal/modules/auth/ports"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RevokedAccessTokenModel stores the JTI of access tokens invalidated on logout.
// Expired entries are purged opportunistically because JWT expiration already
// makes them unusable.
type RevokedAccessTokenModel struct {
	JTI       string    `gorm:"primaryKey;column:jti;size:64"`
	UserID    uint      `gorm:"column:user_id;not null"`
	ExpiresAt time.Time `gorm:"column:expires_at;not null;index"`
	RevokedAt time.Time `gorm:"column:revoked_at;not null"`
}

func (RevokedAccessTokenModel) TableName() string {
	return "revoked_access_tokens"
}

type GormAccessTokenRevocationStore struct {
	db  *gorm.DB
	now func() time.Time
}

func NewGormAccessTokenRevocationStore(db *gorm.DB) ports.AccessTokenRevocationStore {
	return &GormAccessTokenRevocationStore{db: db, now: time.Now}
}

func (s *GormAccessTokenRevocationStore) Revoke(ctx context.Context, jti string, userID uint, expiresAt time.Time, now time.Time) error {
	if err := s.db.WithContext(ctx).Where("expires_at < ?", now).Delete(&RevokedAccessTokenModel{}).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&RevokedAccessTokenModel{
		JTI:       jti,
		UserID:    userID,
		ExpiresAt: expiresAt,
		RevokedAt: now,
	}).Error
}

func (s *GormAccessTokenRevocationStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&RevokedAccessTokenModel{}).Where("jti = ?", jti).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

var _ ports.AccessTokenRevocationStore = (*GormAccessTokenRevocationStore)(nil)
