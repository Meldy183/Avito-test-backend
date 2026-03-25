package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
)

type mockAuthSvc struct{}

func (m *mockAuthSvc) DummyLogin(_ context.Context, role string) (string, error) {
	if role != "admin" && role != "user" {
		return "", service.ErrInvalidRole
	}
	return "mock-token", nil
}
func (m *mockAuthSvc) Register(_ context.Context, _, _, _ string) (*model.User, error) {
	return &model.User{}, nil
}
func (m *mockAuthSvc) Login(_ context.Context, _, _ string) (string, error) { return "", nil }

func TestDummyLogin_ValidRole(t *testing.T) {
	h := NewAuthHandler(&mockAuthSvc{})

	body, _ := json.Marshal(map[string]string{"role": "admin"})
	r := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.DummyLogin(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["token"] == "" {
		t.Error("expected non-empty token")
	}
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	h := NewAuthHandler(&mockAuthSvc{})

	body, _ := json.Marshal(map[string]string{"role": "superadmin"})
	r := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.DummyLogin(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestDummyLogin_MissingBody(t *testing.T) {
	h := NewAuthHandler(&mockAuthSvc{})

	r := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewReader([]byte("{}")))
	w := httptest.NewRecorder()

	h.DummyLogin(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
