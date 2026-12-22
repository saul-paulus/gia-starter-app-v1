package mocks

import "gia-starter-app-V1/internal/modules/auth/domain"

type AuthRepositoryMock struct {
	FindByEmailFunc func(email string) (*domain.AuthUser, error)
}

func (m *AuthRepositoryMock) FindByEmail(email string) (*domain.AuthUser, error) {
	if m.FindByEmailFunc != nil {
		return m.FindByEmailFunc(email)
	}
	return nil, nil
}
