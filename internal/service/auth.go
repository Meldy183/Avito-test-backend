package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/jwt"
)

const (
	DummyAdminID = "00000000-0000-0000-0000-000000000001"
	DummyUserID  = "00000000-0000-0000-0000-000000000002"
)

type UserRepo interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
}

type AuthService struct {
	users  UserRepo
	secret string
	ttl    time.Duration
}

func NewAuthService(users UserRepo, secret string, ttl time.Duration) *AuthService {
	return &AuthService{users: users, secret: secret, ttl: ttl}
}

func (s *AuthService) DummyLogin(_ context.Context, role string) (string, error) {
	var userID uuid.UUID
	switch role {
	case model.RoleAdmin:
		userID = uuid.MustParse(DummyAdminID)
	case model.RoleUser:
		userID = uuid.MustParse(DummyUserID)
	default:
		return "", ErrInvalidRole
	}
	return jwt.Sign(userID, role, s.secret, s.ttl)
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := &model.User{
		UserID:    uuid.New(),
		Email:     email,
		Role:      role,
		Password:  string(hash),
		CreatedAt: time.Now().UTC(),
	}
	if err = s.users.Create(ctx, user); err != nil {
		if errors.Is(err, storage.ErrEmailTaken) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("get user: %w", err)
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}
	return jwt.Sign(user.UserID, user.Role, s.secret, s.ttl)
}
