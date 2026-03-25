package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestAuthService_DummyLogin_ValidRoles(t *testing.T) {
	svc := NewAuthService(nil, "secret", 0)

	for _, role := range []string{"admin", "user"} {
		token, err := svc.DummyLogin(context.Background(), role)
		if err != nil {
			t.Errorf("role=%s: unexpected error: %v", role, err)
		}
		if token == "" {
			t.Errorf("role=%s: empty token", role)
		}
	}
}

func TestAuthService_DummyLogin_FixedUUIDs(t *testing.T) {
	svc := NewAuthService(nil, "secret", 0)

	// UUID из константы парсится без ошибки
	_ = uuid.MustParse(DummyAdminID)
	_ = uuid.MustParse(DummyUserID)

	// одна роль → токен генерируется без ошибки
	_, err := svc.DummyLogin(context.Background(), "admin")
	if err != nil {
		t.Errorf("unexpected error for admin: %v", err)
	}
}

func TestAuthService_DummyLogin_InvalidRole(t *testing.T) {
	svc := NewAuthService(nil, "secret", 0)
	_, err := svc.DummyLogin(context.Background(), "superadmin")
	if !errors.Is(err, ErrInvalidRole) {
		t.Errorf("expected ErrInvalidRole, got %v", err)
	}
}
