package mocks

import (
	"context"

	"gia-starter-app-V1/internal/modules/users/domain"
)

type UsersRepositoryMock struct {
	CreateUserFunc      func(ctx context.Context, user domain.User) error
	FindByEmailUserFunc func(ctx context.Context, email string) (*domain.User, error)
	FindByIDFunc        func(ctx context.Context, id uint) (*domain.User, error)
	FindAllFunc         func(ctx context.Context) ([]domain.User, error)
	UpdateUserFunc      func(ctx context.Context, user domain.User) error
	DeleteUserFunc      func(ctx context.Context, id uint) error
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

func (m *UsersRepositoryMock) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *UsersRepositoryMock) FindAll(ctx context.Context) ([]domain.User, error) {
	if m.FindAllFunc != nil {
		return m.FindAllFunc(ctx)
	}
	return nil, nil
}

func (m *UsersRepositoryMock) UpdateUser(ctx context.Context, user domain.User) error {
	if m.UpdateUserFunc != nil {
		return m.UpdateUserFunc(ctx, user)
	}
	return nil
}

func (m *UsersRepositoryMock) DeleteUser(ctx context.Context, id uint) error {
	if m.DeleteUserFunc != nil {
		return m.DeleteUserFunc(ctx, id)
	}
	return nil
}
