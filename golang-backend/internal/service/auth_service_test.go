package service_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"

	apperrors "golang-backend/internal/errors"
	"golang-backend/internal/model"
	repoMock "golang-backend/internal/repository/mock"
	"golang-backend/internal/service"
)

func newTestService(userRepo *repoMock.MockUserRepository, tokenStore *repoMock.MockTokenStore) service.AuthService {
	return service.NewAuthService(userRepo, tokenStore, "test-secret", 15*time.Minute, 168*time.Hour)
}

func TestRegister_Success(t *testing.T) {
	userRepo := new(repoMock.MockUserRepository)
	tokenStore := new(repoMock.MockTokenStore)
	svc := newTestService(userRepo, tokenStore)

	req := &model.RegisterRequest{
		Username:        "testuser",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	userRepo.On("FindByUsername", "testuser").Return(nil, gorm.ErrRecordNotFound)
	userRepo.On("Create", mock.AnythingOfType("*model.User")).Return(nil)

	err := svc.Register(req)

	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
}

func TestRegister_PasswordMismatch(t *testing.T) {
	userRepo := new(repoMock.MockUserRepository)
	tokenStore := new(repoMock.MockTokenStore)
	svc := newTestService(userRepo, tokenStore)

	req := &model.RegisterRequest{
		Username:        "testuser",
		Password:        "password123",
		ConfirmPassword: "different",
	}

	err := svc.Register(req)

	assert.ErrorIs(t, err, apperrors.ErrPasswordMismatch)
}

func TestRegister_UsernameExists(t *testing.T) {
	userRepo := new(repoMock.MockUserRepository)
	tokenStore := new(repoMock.MockTokenStore)
	svc := newTestService(userRepo, tokenStore)

	req := &model.RegisterRequest{
		Username:        "testuser",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	userRepo.On("FindByUsername", "testuser").Return(&model.User{Username: "testuser"}, nil)

	err := svc.Register(req)

	assert.ErrorIs(t, err, apperrors.ErrUsernameExists)
	userRepo.AssertExpectations(t)
}

func TestLogin_InvalidCredential(t *testing.T) {
	userRepo := new(repoMock.MockUserRepository)
	tokenStore := new(repoMock.MockTokenStore)
	svc := newTestService(userRepo, tokenStore)

	req := &model.LoginRequest{
		Username: "notexist",
		Password: "password123",
	}

	userRepo.On("FindByUsername", "notexist").Return(nil, gorm.ErrRecordNotFound)

	_, err := svc.Login(req)

	assert.ErrorIs(t, err, apperrors.ErrInvalidCredential)
	userRepo.AssertExpectations(t)
}
