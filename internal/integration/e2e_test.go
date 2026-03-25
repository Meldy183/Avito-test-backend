// Пакет integration содержит E2E-тесты, проверяющие полные бизнес-сценарии
// через HTTP-слой с реальными сервисами и in-memory репозиториями.
package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/handler"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

// ── in-memory репозитории ────────────────────────────────────────────────────

type memUserRepo struct {
	mu      sync.RWMutex
	byID    map[uuid.UUID]*model.User
	byEmail map[string]*model.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		byID:    make(map[uuid.UUID]*model.User),
		byEmail: make(map[string]*model.User),
	}
}

func (r *memUserRepo) Create(_ context.Context, u *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byEmail[u.Email]; exists {
		return storage.ErrEmailTaken
	}
	cp := *u
	r.byID[u.UserID] = &cp
	r.byEmail[u.Email] = &cp
	return nil
}

func (r *memUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byEmail[email]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

// ---

type memRoomRepo struct {
	mu    sync.RWMutex
	rooms map[uuid.UUID]*model.Room
}

func newMemRoomRepo() *memRoomRepo {
	return &memRoomRepo{rooms: make(map[uuid.UUID]*model.Room)}
}

func (r *memRoomRepo) Create(_ context.Context, room *model.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *room
	r.rooms[room.RoomID] = &cp
	return nil
}

func (r *memRoomRepo) List(_ context.Context) ([]model.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rooms := make([]model.Room, 0, len(r.rooms))
	for _, v := range r.rooms {
		rooms = append(rooms, *v)
	}
	return rooms, nil
}

func (r *memRoomRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	room, ok := r.rooms[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *room
	return &cp, nil
}

// ---

type memScheduleRepo struct {
	mu       sync.RWMutex
	byRoomID map[uuid.UUID]*model.Schedule
}

func newMemScheduleRepo() *memScheduleRepo {
	return &memScheduleRepo{byRoomID: make(map[uuid.UUID]*model.Schedule)}
}

func (r *memScheduleRepo) Create(_ context.Context, s *model.Schedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byRoomID[s.RoomID]; exists {
		return storage.ErrScheduleExists
	}
	cp := *s
	r.byRoomID[s.RoomID] = &cp
	return nil
}

func (r *memScheduleRepo) GetByRoomID(_ context.Context, roomID uuid.UUID) (*model.Schedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byRoomID[roomID]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *s
	return &cp, nil
}

// ---

type memSlotRepo struct {
	mu    sync.RWMutex
	slots map[uuid.UUID]*model.Slot
}

func newMemSlotRepo() *memSlotRepo {
	return &memSlotRepo{slots: make(map[uuid.UUID]*model.Slot)}
}

func (r *memSlotRepo) BulkUpsert(_ context.Context, slots []model.Slot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range slots {
		if _, exists := r.slots[s.SlotID]; !exists {
			cp := s
			r.slots[s.SlotID] = &cp
		}
	}
	return nil
}

func (r *memSlotRepo) ListAvailable(_ context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, 1)
	var result []model.Slot
	for _, s := range r.slots {
		if s.RoomID == roomID && !s.Start.Before(dayStart) && s.Start.Before(dayEnd) {
			result = append(result, *s)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Start.Before(result[j].Start)
	})
	return result, nil
}

func (r *memSlotRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Slot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.slots[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *s
	return &cp, nil
}

// ---

type memBookingRepo struct {
	mu       sync.RWMutex
	bookings map[uuid.UUID]*model.Booking
	slots    *memSlotRepo
}

func newMemBookingRepo(slots *memSlotRepo) *memBookingRepo {
	return &memBookingRepo{
		bookings: make(map[uuid.UUID]*model.Booking),
		slots:    slots,
	}
}

func (r *memBookingRepo) CreateWithLock(_ context.Context, b *model.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.bookings {
		if existing.SlotID == b.SlotID && existing.Status == model.StatusActive {
			return storage.ErrSlotAlreadyBooked
		}
	}
	cp := *b
	r.bookings[b.BookingID] = &cp
	return nil
}

func (r *memBookingRepo) UpdateConferenceLink(_ context.Context, bookingID uuid.UUID, link string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok := r.bookings[bookingID]; ok {
		b.ConferenceLink = &link
	}
	return nil
}

func (r *memBookingRepo) List(_ context.Context, page, pageSize int) ([]model.Booking, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := make([]model.Booking, 0, len(r.bookings))
	for _, b := range r.bookings {
		all = append(all, *b)
	}
	total := len(all)
	offset := (page - 1) * pageSize
	if offset >= total {
		return []model.Booking{}, total, nil
	}
	end := min(offset+pageSize, total)
	return all[offset:end], total, nil
}

func (r *memBookingRepo) ListByUserFuture(_ context.Context, userID uuid.UUID) ([]model.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	now := time.Now().UTC()
	var result []model.Booking
	for _, b := range r.bookings {
		if b.UserID != userID {
			continue
		}
		slot, err := r.slots.GetByID(context.Background(), b.SlotID)
		if err != nil {
			continue
		}
		if !slot.Start.Before(now) {
			result = append(result, *b)
		}
	}
	return result, nil
}

func (r *memBookingRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.bookings[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *b
	return &cp, nil
}

func (r *memBookingRepo) Cancel(_ context.Context, bookingID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok := r.bookings[bookingID]; ok {
		b.Status = model.StatusCancelled
	}
	return nil
}

// ── сборка приложения ────────────────────────────────────────────────────────

const testJWTSecret = "integration-test-secret"

func buildApp() http.Handler {
	users := newMemUserRepo()
	rooms := newMemRoomRepo()
	schedules := newMemScheduleRepo()
	slots := newMemSlotRepo()
	bookings := newMemBookingRepo(slots)

	authSvc := service.NewAuthService(users, testJWTSecret, time.Hour)
	roomSvc := service.NewRoomService(rooms)
	scheduleSvc := service.NewScheduleService(schedules, rooms)
	slotSvc := service.NewSlotService(slots, schedules, rooms)
	bookingSvc := service.NewBookingService(bookings, slots, &service.StubConferenceService{})

	return handler.NewRouter(
		testJWTSecret,
		handler.NewAuthHandler(authSvc),
		handler.NewRoomHandler(roomSvc),
		handler.NewScheduleHandler(scheduleSvc),
		handler.NewSlotHandler(slotSvc),
		handler.NewBookingHandler(bookingSvc),
	)
}

// ── HTTP-хелперы ─────────────────────────────────────────────────────────────

func do(t *testing.T, app http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(bodyBytes))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	return w
}

func getToken(t *testing.T, app http.Handler, role string) string {
	t.Helper()
	w := do(t, app, http.MethodPost, "/dummyLogin", map[string]string{"role": role}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("dummyLogin(%s): got %d, body: %s", role, w.Code, w.Body.String())
	}
	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode token: %v", err)
	}
	return resp["token"]
}

// nextMonday возвращает ближайший понедельник минимум через 7 дней.
func nextMonday() string {
	d := time.Now().UTC().AddDate(0, 0, 7)
	for d.Weekday() != time.Monday {
		d = d.AddDate(0, 0, 1)
	}
	return d.Format("2006-01-02")
}

func decodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.NewDecoder(w.Body).Decode(&m); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return m
}

// ── E2E тесты ────────────────────────────────────────────────────────────────

// TestE2E_CreateRoom_Schedule_Booking проверяет полный сценарий:
// создание переговорки → расписания → получение слотов → создание брони.
func TestE2E_CreateRoom_Schedule_Booking(t *testing.T) {
	app := buildApp()
	adminToken := getToken(t, app, model.RoleAdmin)
	userToken := getToken(t, app, model.RoleUser)

	// 1. Создать переговорку
	w := do(t, app, http.MethodPost, "/rooms/create",
		map[string]any{"name": "E2E Переговорка"}, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create room: got %d, body: %s", w.Code, w.Body.String())
	}
	roomID := decodeBody(t, w)["room"].(map[string]any)["id"].(string)

	// 2. Создать расписание (понедельники, 09:00–11:00, 4 слота по 30 мин)
	w = do(t, app, http.MethodPost, fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		map[string]any{
			"daysOfWeek": []int{1},
			"startTime":  "09:00",
			"endTime":    "11:00",
		}, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create schedule: got %d, body: %s", w.Code, w.Body.String())
	}

	// 3. Получить доступные слоты
	date := nextMonday()
	w = do(t, app, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date), nil, userToken)
	if w.Code != http.StatusOK {
		t.Fatalf("list slots: got %d, body: %s", w.Code, w.Body.String())
	}
	slots := decodeBody(t, w)["slots"].([]any)
	if len(slots) == 0 {
		t.Fatal("expected at least one slot, got none")
	}
	slotID := slots[0].(map[string]any)["id"].(string)

	// 4. Создать бронь от имени user
	w = do(t, app, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID}, userToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create booking: got %d, body: %s", w.Code, w.Body.String())
	}
	bookingData := decodeBody(t, w)["booking"].(map[string]any)
	bookingID := bookingData["id"].(string)
	if bookingData["status"].(string) != model.StatusActive {
		t.Errorf("expected status active, got %s", bookingData["status"])
	}

	// 5. Убедиться, что бронь видна в /bookings/my
	w = do(t, app, http.MethodGet, "/bookings/my", nil, userToken)
	if w.Code != http.StatusOK {
		t.Fatalf("bookings/my: got %d", w.Code)
	}
	myBookings := decodeBody(t, w)["bookings"].([]any)
	found := false
	for _, b := range myBookings {
		if b.(map[string]any)["id"].(string) == bookingID {
			found = true
		}
	}
	if !found {
		t.Errorf("booking %s not found in /bookings/my", bookingID)
	}

	// 6. Попытка забронировать тот же слот снова должна вернуть 409
	w = do(t, app, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID}, userToken)
	if w.Code != http.StatusConflict {
		t.Errorf("double booking: expected 409, got %d", w.Code)
	}
}

// TestE2E_CancelBooking проверяет сценарий отмены брони и её идемпотентность.
func TestE2E_CancelBooking(t *testing.T) {
	app := buildApp()
	adminToken := getToken(t, app, model.RoleAdmin)
	userToken := getToken(t, app, model.RoleUser)

	// Подготовка: переговорка + расписание + слот + бронь
	w := do(t, app, http.MethodPost, "/rooms/create",
		map[string]any{"name": "Cancel Room"}, adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create room: got %d", w.Code)
	}
	roomID := decodeBody(t, w)["room"].(map[string]any)["id"].(string)

	w = do(t, app, http.MethodPost, fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		map[string]any{"daysOfWeek": []int{1}, "startTime": "10:00", "endTime": "10:30"},
		adminToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create schedule: got %d", w.Code)
	}

	date := nextMonday()
	w = do(t, app, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date), nil, userToken)
	if w.Code != http.StatusOK {
		t.Fatalf("list slots: got %d", w.Code)
	}
	slots := decodeBody(t, w)["slots"].([]any)
	if len(slots) == 0 {
		t.Fatal("expected at least one slot")
	}
	slotID := slots[0].(map[string]any)["id"].(string)

	w = do(t, app, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID}, userToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("create booking: got %d", w.Code)
	}
	bookingID := decodeBody(t, w)["booking"].(map[string]any)["id"].(string)

	// Первая отмена
	w = do(t, app, http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	if w.Code != http.StatusOK {
		t.Fatalf("cancel booking: got %d, body: %s", w.Code, w.Body.String())
	}
	status := decodeBody(t, w)["booking"].(map[string]any)["status"].(string)
	if status != model.StatusCancelled {
		t.Errorf("expected status cancelled, got %s", status)
	}

	// Повторная отмена — идемпотентность, должна вернуть 200
	w = do(t, app, http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	if w.Code != http.StatusOK {
		t.Fatalf("idempotent cancel: expected 200, got %d", w.Code)
	}
	status = decodeBody(t, w)["booking"].(map[string]any)["status"].(string)
	if status != model.StatusCancelled {
		t.Errorf("expected status cancelled after second cancel, got %s", status)
	}
}
