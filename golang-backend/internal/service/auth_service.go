package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	apperrors "golang-backend/internal/errors"
	"golang-backend/internal/model"
	"golang-backend/internal/repository"
)

type AuthService interface {
	Register(req *model.RegisterRequest) error
	Login(req *model.LoginRequest) (*model.LoginResponse, error)
	RefreshToken(refreshToken string) (*model.RefreshResponse, error)
}

type authService struct {
	userRepo      repository.UserRepository
	tokenStore    repository.TokenStore
	jwtSecret     string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

func NewAuthService(
	userRepo repository.UserRepository,
	tokenStore repository.TokenStore,
	jwtSecret string,
	accessExpiry time.Duration,
	refreshExpiry time.Duration,
) AuthService {
	return &authService{
		userRepo:      userRepo,
		tokenStore:    tokenStore,
		jwtSecret:     jwtSecret,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (s *authService) Register(req *model.RegisterRequest) error {
	if req.Password != req.ConfirmPassword {
		return apperrors.ErrPasswordMismatch
	}

	_, err := s.userRepo.FindByUsername(req.Username)
	if err == nil {
		return apperrors.ErrUsernameExists
	}
	if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("find user: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return s.userRepo.Create(&model.User{
		Username: req.Username,
		Password: string(hashedPassword),
	})
}

func (s *authService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, apperrors.ErrInvalidCredential
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, apperrors.ErrInvalidCredential
	}

	accessToken, err := s.generateToken(user.ID, user.Username, s.accessExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.generateToken(user.ID, user.Username, s.refreshExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	ctx := context.Background()
	if err := s.tokenStore.SetRefreshToken(ctx, user.ID, refreshToken, s.refreshExpiry); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Username:     user.Username,
	}, nil
}

func (s *authService) RefreshToken(refreshToken string) (*model.RefreshResponse, error) {
	claims, err := s.parseToken(refreshToken)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}

	userID := uint(claims["user_id"].(float64))
	username := claims["username"].(string)

	ctx := context.Background()
	stored, err := s.tokenStore.GetRefreshToken(ctx, userID)
	if err != nil || stored != refreshToken {
		return nil, apperrors.ErrInvalidToken
	}

	accessToken, err := s.generateToken(userID, username, s.accessExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &model.RefreshResponse{AccessToken: accessToken}, nil
}

func (s *authService) generateToken(userID uint, username string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(expiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *authService) parseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, apperrors.ErrInvalidToken
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, apperrors.ErrInvalidToken
	}
	return claims, nil
}
