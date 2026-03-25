package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	jwtpkg "github.com/avito-internships/test-backend-1-Meldy183/pkg/jwt"
)

const testSecret = "test-secret"

func testToken(t *testing.T, role string) string {
	t.Helper()
	var userID uuid.UUID
	switch role {
	case "admin":
		userID = uuid.MustParse(service.DummyAdminID)
	default:
		userID = uuid.MustParse(service.DummyUserID)
	}
	token, err := jwtpkg.Sign(userID, role, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return token
}

func bearer(token string) string {
	return "Bearer " + token
}

// --- mock services for handler tests ---

type mockRoomSvc struct {
	rooms []model.Room
	err   error
}

func (m *mockRoomSvc) Create(_ context.Context, name string, desc *string, capacity *int) (*model.Room, error) {
	if m.err != nil {
		return nil, m.err
	}
	now := time.Now()
	return &model.Room{RoomID: uuid.New(), Name: name, Description: desc, Capacity: capacity, CreatedAt: &now}, nil
}
func (m *mockRoomSvc) List(_ context.Context) ([]model.Room, error) {
	return m.rooms, m.err
}

// --- tests ---

func TestInfo(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/_info", nil)
	w := httptest.NewRecorder()
	Info(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("/_info: got %d, want 200", w.Code)
	}
}

func TestRoomCreate_AdminSuccess(t *testing.T) {
	router := buildTestRouter(&mockRoomSvc{})
	body, _ := json.Marshal(map[string]any{"name": "Зал А"})
	r := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRoomCreate_UserForbidden(t *testing.T) {
	router := buildTestRouter(&mockRoomSvc{})
	body, _ := json.Marshal(map[string]any{"name": "Зал А"})
	r := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestRoomCreate_NoAuth(t *testing.T) {
	router := buildTestRouter(&mockRoomSvc{})
	body, _ := json.Marshal(map[string]any{"name": "Зал А"})
	r := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestRoomCreate_MissingName(t *testing.T) {
	router := buildTestRouter(&mockRoomSvc{})
	body, _ := json.Marshal(map[string]any{})
	r := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestRoomList_AnyRole(t *testing.T) {
	rooms := []model.Room{{RoomID: uuid.New(), Name: "A"}}
	router := buildTestRouter(&mockRoomSvc{rooms: rooms})
	r := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	roomList := resp["rooms"].([]any)
	if len(roomList) != 1 {
		t.Errorf("expected 1 room, got %d", len(roomList))
	}
}

func buildTestRouter(roomSvc RoomSvc) http.Handler {
	authSvc := &mockAuthSvc{}
	return NewRouter(
		testSecret,
		NewAuthHandler(authSvc),
		NewRoomHandler(roomSvc),
		NewScheduleHandler(nil),
		NewSlotHandler(nil),
		NewBookingHandler(nil),
	)
}
