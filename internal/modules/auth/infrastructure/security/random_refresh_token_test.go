package security

import (
	"testing"
	"time"

	"gia-starter-app-V1/internal/shared/errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRandomRefreshTokenGenerator(t *testing.T) {
	now := time.Date(2026, time.December, 23, 10, 0, 0, 0, time.UTC)
	gen := NewRandomRefreshTokenGenerator(7*24*time.Hour, fixedClock(now))

	first, expiresAt, err := gen.Generate()
	require.NoError(t, err)
	assert.NotEmpty(t, first)
	assert.Equal(t, now.Add(7*24*time.Hour), expiresAt)

	second, _, err := gen.Generate()
	require.NoError(t, err)
	assert.NotEqual(t, first, second)
}

func TestRandomRefreshTokenGeneratorRejectsInvalidConfig(t *testing.T) {
	_, _, err := NewRandomRefreshTokenGenerator(0, fixedClock(time.Now())).Generate()
	assert.ErrorIs(t, err, errors.ErrInternal)
}
