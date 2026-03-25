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

// --- mocks ---

type mockSlotRepo struct {
	slot *model.Slot
	err  error
}

func (m *mockSlotRepo) BulkUpsert(_ context.Context, _ []model.Slot) error { return nil }
func (m *mockSlotRepo) ListAvailable(_ context.Context, _ uuid.UUID, _ time.Time) ([]model.Slot, error) {
	return nil, nil
}
func (m *mockSlotRepo) GetByID(_ context.Context, _ uuid.UUID) (*model.Slot, error) {
	return m.slot, m.err
}

type mockBookingRepo struct {
	booking   *model.Booking
	getErr    error
	createErr error
	cancelled bool
}

func (m *mockBookingRepo) CreateWithLock(_ context.Context, b *model.Booking) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.booking = b
	return nil
}
func (m *mockBookingRepo) UpdateConferenceLink(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (m *mockBookingRepo) List(_ context.Context, _, _ int) ([]model.Booking, int, error) {
	return nil, 0, nil
}
func (m *mockBookingRepo) ListByUserFuture(_ context.Context, _ uuid.UUID) ([]model.Booking, error) {
	return nil, nil
}
func (m *mockBookingRepo) GetByID(_ context.Context, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.getErr
}
func (m *mockBookingRepo) Cancel(_ context.Context, _ uuid.UUID) error {
	m.cancelled = true
	return nil
}

// --- tests ---

func TestBookingService_Create_PastSlot(t *testing.T) {
	pastTime := time.Now().UTC().Add(-1 * time.Hour)
	slot := &model.Slot{SlotID: uuid.New(), Start: pastTime}

	svc := NewBookingService(&mockBookingRepo{}, &mockSlotRepo{slot: slot}, nil)
	_, err := svc.Create(context.Background(), uuid.New(), slot.SlotID, false)
	if !errors.Is(err, ErrSlotInPast) {
		t.Errorf("expected ErrSlotInPast, got %v", err)
	}
}

func TestBookingService_Create_SlotNotFound(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{}, &mockSlotRepo{err: storage.ErrNotFound}, nil)
	_, err := svc.Create(context.Background(), uuid.New(), uuid.New(), false)
	if !errors.Is(err, ErrSlotNotFound) {
		t.Errorf("expected ErrSlotNotFound, got %v", err)
	}
}

func TestBookingService_Create_SlotAlreadyBooked(t *testing.T) {
	futureSlot := &model.Slot{SlotID: uuid.New(), Start: time.Now().UTC().Add(time.Hour)}
	svc := NewBookingService(
		&mockBookingRepo{createErr: storage.ErrSlotAlreadyBooked},
		&mockSlotRepo{slot: futureSlot},
		nil,
	)
	_, err := svc.Create(context.Background(), uuid.New(), futureSlot.SlotID, false)
	if !errors.Is(err, ErrSlotAlreadyBooked) {
		t.Errorf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}

func TestBookingService_Cancel_Idempotent(t *testing.T) {
	bookingID := uuid.New()
	userID := uuid.New()
	existing := &model.Booking{BookingID: bookingID, UserID: userID, Status: "cancelled"}
	repo := &mockBookingRepo{booking: existing}

	svc := NewBookingService(repo, &mockSlotRepo{}, nil)
	b, err := svc.Cancel(context.Background(), bookingID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Status != "cancelled" {
		t.Error("expected status cancelled")
	}
	if repo.cancelled {
		t.Error("Cancel should not be called when booking is already cancelled")
	}
}

func TestBookingService_Cancel_Forbidden(t *testing.T) {
	bookingID := uuid.New()
	ownerID := uuid.New()
	otherID := uuid.New()
	existing := &model.Booking{BookingID: bookingID, UserID: ownerID, Status: "active"}

	svc := NewBookingService(&mockBookingRepo{booking: existing}, &mockSlotRepo{}, nil)
	_, err := svc.Cancel(context.Background(), bookingID, otherID)
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestBookingService_Cancel_NotFound(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{getErr: storage.ErrNotFound}, &mockSlotRepo{}, nil)
	_, err := svc.Cancel(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, ErrBookingNotFound) {
		t.Errorf("expected ErrBookingNotFound, got %v", err)
	}
}
