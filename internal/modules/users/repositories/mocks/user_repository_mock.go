package mocks

import (
	"context"

	"gia-starter-app-V1/internal/modules/users/domain"
)

type UsersRepositoryMock struct {
	CreateUserFunc      func(ctx context.Context, user domain.User) error
	FindByEmailUserFunc func(ctx context.Context, email string) (*domain.User, error)
}

func (m *UsersRepositoryMock) CreateUser(ctx context.Context, user domain.User) error {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(ctx, user)
	}
	return nil
}

func (m *UsersRepositoryMock) FindByEmailUser(ctx context.Context, email string) (*domain.User, error) {
	if m.FindByEmailUserFunc != nil {
		return m.FindByEmailUserFunc(ctx, email)
	}
	return nil, nil
}
