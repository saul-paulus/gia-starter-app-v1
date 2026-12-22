package security

import (
	"crypto/rand"
	"encoding/base64"
	"time"

	"gia-starter-app-V1/internal/modules/auth/ports"
	appErrors "gia-starter-app-V1/internal/shared/errors"
)

type RandomRefreshTokenGenerator struct {
	ttl   time.Duration
	clock ports.Clock
}

func NewRandomRefreshTokenGenerator(ttl time.Duration, clock ports.Clock) *RandomRefreshTokenGenerator {
	return &RandomRefreshTokenGenerator{ttl: ttl, clock: clock}
}

func (g *RandomRefreshTokenGenerator) Generate() (string, time.Time, error) {
	if g.ttl <= 0 || g.clock == nil {
		return "", time.Time{}, appErrors.ErrInternal
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, appErrors.ErrInternal
	}
	return base64.RawURLEncoding.EncodeToString(buf), g.clock.Now().Add(g.ttl), nil
}

var _ ports.RefreshTokenGenerator = (*RandomRefreshTokenGenerator)(nil)
