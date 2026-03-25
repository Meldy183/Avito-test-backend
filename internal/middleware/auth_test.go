package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	jwtpkg "github.com/avito-internships/test-backend-1-Meldy183/pkg/jwt"
)

const testSecret = "test-secret"

func testToken(role string) string {
	token, _ := jwtpkg.Sign(uuid.New(), role, testSecret, time.Hour)
	return token
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func TestAuth_MissingHeader(t *testing.T) {
	handler := Auth(testSecret)(http.HandlerFunc(okHandler))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuth_InvalidToken(t *testing.T) {
	handler := Auth(testSecret)(http.HandlerFunc(okHandler))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer invalid.token.value")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuth_WrongSecret(t *testing.T) {
	handler := Auth("other-secret")(http.HandlerFunc(okHandler))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+testToken("user"))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuth_ValidToken(t *testing.T) {
	handler := Auth(testSecret)(http.HandlerFunc(okHandler))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+testToken("admin"))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestClaimsFromCtx_Empty(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	claims := ClaimsFromCtx(r.Context())
	if claims != nil {
		t.Error("expected nil claims from empty context")
	}
}

func TestClaimsFromCtx_WithClaims(t *testing.T) {
	var capturedRole string
	handler := Auth(testSecret)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromCtx(r.Context())
		if claims != nil {
			capturedRole = claims.Role
		}
	}))

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+testToken("admin"))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if capturedRole != "admin" {
		t.Errorf("expected role admin, got %q", capturedRole)
	}
}
