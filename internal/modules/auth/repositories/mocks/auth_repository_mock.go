package mocks

import (
	"context"

	"gia-starter-app-V1/internal/modules/auth/domain"
)

type AuthRepositoryMock struct {
	FindByEmailFunc func(ctx context.Context, email string) (*domain.AuthAccount, error)
	FindByIDFunc    func(ctx context.Context, userID uint) (*domain.AuthAccount, error)
}

func (m *AuthRepositoryMock) FindByEmail(ctx context.Context, email string) (*domain.AuthAccount, error) {
	if m.FindByEmailFunc != nil {
		return m.FindByEmailFunc(ctx, email)
	}
	return nil, nil
}

func (m *AuthRepositoryMock) FindByID(ctx context.Context, userID uint) (*domain.AuthAccount, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, userID)
	}
	return nil, nil
}
