package ports

import "time"

type RefreshTokenGenerator interface {
	Generate() (rawToken string, expiresAt time.Time, err error)
}
