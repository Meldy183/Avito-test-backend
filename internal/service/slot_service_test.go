package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type mockSlotRepoFull struct {
	slots  []model.Slot
	getErr error
}

func (m *mockSlotRepoFull) BulkUpsert(_ context.Context, _ []model.Slot) error { return nil }
func (m *mockSlotRepoFull) ListAvailable(_ context.Context, _ uuid.UUID, _ time.Time) ([]model.Slot, error) {
	return m.slots, nil
}
func (m *mockSlotRepoFull) GetByID(_ context.Context, _ uuid.UUID) (*model.Slot, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return &model.Slot{}, nil
}

type mockScheduleRepoFull struct {
	schedule *model.Schedule
	err      error
}

func (m *mockScheduleRepoFull) Create(_ context.Context, _ *model.Schedule) error { return nil }
func (m *mockScheduleRepoFull) GetByRoomID(_ context.Context, _ uuid.UUID) (*model.Schedule, error) {
	return m.schedule, m.err
}

func TestSlotService_ListAvailable_RoomNotFound(t *testing.T) {
	svc := NewSlotService(
		&mockSlotRepoFull{},
		&mockScheduleRepoFull{},
		&mockRoomRepo{err: storage.ErrNotFound},
	)
	_, err := svc.ListAvailable(context.Background(), uuid.New(), time.Now())
	if !errors.Is(err, ErrRoomNotFound) {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestSlotService_ListAvailable_NoSchedule(t *testing.T) {
	svc := NewSlotService(
		&mockSlotRepoFull{},
		&mockScheduleRepoFull{err: storage.ErrNotFound},
		&mockRoomRepo{room: &model.Room{RoomID: uuid.New()}},
	)
	slots, err := svc.ListAvailable(context.Background(), uuid.New(), time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(slots) != 0 {
		t.Error("expected empty slots when no schedule")
	}
}

func TestSlotService_ListAvailable_WrongWeekday(t *testing.T) {
	// расписание только на пн-пт, дата — воскресенье
	date := time.Date(2024, 6, 16, 0, 0, 0, 0, time.UTC) // воскресенье = 7
	schedule := &model.Schedule{
		DaysOfWeek: []int32{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "18:00",
	}

	svc := NewSlotService(
		&mockSlotRepoFull{},
		&mockScheduleRepoFull{schedule: schedule},
		&mockRoomRepo{room: &model.Room{RoomID: uuid.New()}},
	)
	slots, err := svc.ListAvailable(context.Background(), uuid.New(), date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(slots) != 0 {
		t.Errorf("expected 0 slots for wrong weekday, got %d", len(slots))
	}
}

func TestSlotService_ListAvailable_Success(t *testing.T) {
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC) // понедельник = 1
	schedule := &model.Schedule{
		DaysOfWeek: []int32{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}
	expectedSlots := []model.Slot{{SlotID: uuid.New()}, {SlotID: uuid.New()}}

	svc := NewSlotService(
		&mockSlotRepoFull{slots: expectedSlots},
		&mockScheduleRepoFull{schedule: schedule},
		&mockRoomRepo{room: &model.Room{RoomID: uuid.New()}},
	)
	slots, err := svc.ListAvailable(context.Background(), uuid.New(), date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(slots) != len(expectedSlots) {
		t.Errorf("expected %d slots, got %d", len(expectedSlots), len(slots))
	}
}

func TestBookingService_List(t *testing.T) {
	bookings := []model.Booking{{BookingID: uuid.New()}, {BookingID: uuid.New()}}
	repo := &mockBookingRepo{}
	// переопределяем List через встраивание.
	svc := &BookingService{
		bookings: &fullMockBookingRepo{bookings: bookings, total: 5},
		slots:    &mockSlotRepo{},
	}
	result, total, err := svc.List(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(result))
	}
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	_ = repo
}

func TestBookingService_My(t *testing.T) {
	bookings := []model.Booking{{BookingID: uuid.New()}}
	svc := &BookingService{
		bookings: &fullMockBookingRepo{bookings: bookings},
		slots:    &mockSlotRepo{},
	}
	result, err := svc.My(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 booking, got %d", len(result))
	}
}

// fullMockBookingRepo реализует BookingRepo полностью.
type fullMockBookingRepo struct {
	bookings []model.Booking
	booking  *model.Booking
	total    int
	err      error
}

func (m *fullMockBookingRepo) CreateWithLock(_ context.Context, _ *model.Booking) error { return m.err }
func (m *fullMockBookingRepo) UpdateConferenceLink(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (m *fullMockBookingRepo) List(_ context.Context, _, _ int) ([]model.Booking, int, error) {
	return m.bookings, m.total, m.err
}
func (m *fullMockBookingRepo) ListByUserFuture(_ context.Context, _ uuid.UUID) ([]model.Booking, error) {
	return m.bookings, m.err
}
func (m *fullMockBookingRepo) GetByID(_ context.Context, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.err
}
func (m *fullMockBookingRepo) Cancel(_ context.Context, _ uuid.UUID) error { return m.err }
