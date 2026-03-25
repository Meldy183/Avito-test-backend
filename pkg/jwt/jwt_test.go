package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSignAndParse(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, err := Sign(userID, "admin", secret, time.Hour)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	claims, err := Parse(token, secret)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID mismatch: got %s, want %s", claims.UserID, userID)
	}
	if claims.Role != "admin" {
		t.Errorf("Role mismatch: got %s, want admin", claims.Role)
	}
}

func TestParse_WrongSecret(t *testing.T) {
	token, _ := Sign(uuid.New(), "user", "secret-a", time.Hour)
	_, err := Parse(token, "secret-b")
	if err == nil {
		t.Error("expected error with wrong secret")
	}
}

func TestParse_ExpiredToken(t *testing.T) {
	token, _ := Sign(uuid.New(), "user", "secret", -time.Hour)
	_, err := Parse(token, "secret")
	if err == nil {
		t.Error("expected error for expired token")
	}
}

func TestParse_InvalidToken(t *testing.T) {
	_, err := Parse("not.a.token", "secret")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}
