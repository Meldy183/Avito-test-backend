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
)

type mockBookingSvc struct {
	booking  *model.Booking
	bookings []model.Booking
	total    int
	err      error
}

func (m *mockBookingSvc) Create(_ context.Context, _, _ uuid.UUID, _ bool) (*model.Booking, error) {
	return m.booking, m.err
}
func (m *mockBookingSvc) List(_ context.Context, _, _ int) ([]model.Booking, int, error) {
	return m.bookings, m.total, m.err
}
func (m *mockBookingSvc) My(_ context.Context, _ uuid.UUID) ([]model.Booking, error) {
	return m.bookings, m.err
}
func (m *mockBookingSvc) Cancel(_ context.Context, _, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.err
}

func newFutureBooking() *model.Booking {
	return &model.Booking{
		BookingID: uuid.New(),
		SlotID:    uuid.New(),
		UserID:    uuid.MustParse(service.DummyUserID),
		Status:    "active",
		CreatedAt: time.Now().UTC(),
	}
}

func buildRouterWithBooking(t *testing.T, svc BookingSvc) http.Handler {
	t.Helper()
	return NewRouter(
		testSecret,
		NewAuthHandler(&mockAuthSvc{}),
		NewRoomHandler(&mockRoomSvc{}),
		NewScheduleHandler(nil),
		NewSlotHandler(nil),
		NewBookingHandler(svc),
	)
}

// --- Create booking ---

func TestBookingCreate_Success(t *testing.T) {
	booking := newFutureBooking()
	router := buildRouterWithBooking(t, &mockBookingSvc{booking: booking})

	body, _ := json.Marshal(map[string]any{"slotId": uuid.New().String()})
	r := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBookingCreate_AdminForbidden(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{})

	body, _ := json.Marshal(map[string]any{"slotId": uuid.New().String()})
	r := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestBookingCreate_InvalidSlotID(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{})

	body, _ := json.Marshal(map[string]any{"slotId": "not-a-uuid"})
	r := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestBookingCreate_SlotInPast(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{err: service.ErrSlotInPast})

	body, _ := json.Marshal(map[string]any{"slotId": uuid.New().String()})
	r := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestBookingCreate_SlotAlreadyBooked(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{err: service.ErrSlotAlreadyBooked})

	body, _ := json.Marshal(map[string]any{"slotId": uuid.New().String()})
	r := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewReader(body))
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

// --- List bookings (admin) ---

func TestBookingList_AdminSuccess(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{bookings: []model.Booking{*newFutureBooking()}, total: 1})

	r := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestBookingList_UserForbidden(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{})

	r := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

// --- My bookings ---

func TestBookingMy_UserSuccess(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{bookings: []model.Booking{}})

	r := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestBookingMy_AdminForbidden(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{})

	r := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

// --- Cancel booking ---

func TestBookingCancel_Success(t *testing.T) {
	booking := newFutureBooking()
	booking.Status = "cancelled"
	router := buildRouterWithBooking(t, &mockBookingSvc{booking: booking})

	r := httptest.NewRequest(http.MethodPost, "/bookings/"+booking.BookingID.String()+"/cancel", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestBookingCancel_NotFound(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{err: service.ErrBookingNotFound})

	r := httptest.NewRequest(http.MethodPost, "/bookings/"+uuid.New().String()+"/cancel", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestBookingCancel_Forbidden(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{err: service.ErrForbidden})

	r := httptest.NewRequest(http.MethodPost, "/bookings/"+uuid.New().String()+"/cancel", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "user")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestBookingCancel_AdminForbidden(t *testing.T) {
	router := buildRouterWithBooking(t, &mockBookingSvc{})

	r := httptest.NewRequest(http.MethodPost, "/bookings/"+uuid.New().String()+"/cancel", nil)
	r.Header.Set("Authorization", bearer(testToken(t, "admin")))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}
