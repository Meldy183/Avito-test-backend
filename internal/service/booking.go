package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type BookingRepo interface {
	CreateWithLock(ctx context.Context, booking *model.Booking) error
	UpdateConferenceLink(ctx context.Context, bookingID uuid.UUID, link string) error
	List(ctx context.Context, page, pageSize int) ([]model.Booking, int, error)
	ListByUserFuture(ctx context.Context, userID uuid.UUID) ([]model.Booking, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Booking, error)
	Cancel(ctx context.Context, bookingID uuid.UUID) error
}

type ConferenceSvc interface {
	CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error)
}

type BookingService struct {
	bookings   BookingRepo
	slots      SlotRepo
	conference ConferenceSvc
}

func NewBookingService(bookings BookingRepo, slots SlotRepo, conference ConferenceSvc) *BookingService {
	return &BookingService{bookings: bookings, slots: slots, conference: conference}
}

func (s *BookingService) Create(
	ctx context.Context, userID, slotID uuid.UUID, createLink bool,
) (*model.Booking, error) {
	slot, err := s.slots.GetByID(ctx, slotID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrSlotNotFound
		}
		return nil, fmt.Errorf("get slot: %w", err)
	}
	if slot.Start.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}

	booking := &model.Booking{
		BookingID: uuid.New(),
		SlotID:    slotID,
		UserID:    userID,
		Status:    model.StatusActive,
		CreatedAt: time.Now().UTC(),
	}
	if err = s.bookings.CreateWithLock(ctx, booking); err != nil {
		if errors.Is(err, storage.ErrSlotAlreadyBooked) {
			return nil, ErrSlotAlreadyBooked
		}
		return nil, fmt.Errorf("create booking: %w", err)
	}

	if createLink && s.conference != nil {
		var link string
		link, err = s.conference.CreateLink(ctx, booking.BookingID)
		if err == nil {
			booking.ConferenceLink = &link
			// best-effort: если не обновится — бронь всё равно создана
			_ = s.bookings.UpdateConferenceLink(ctx, booking.BookingID, link)
		}
	}

	return booking, nil
}

func (s *BookingService) List(ctx context.Context, page, pageSize int) ([]model.Booking, int, error) {
	return s.bookings.List(ctx, page, pageSize)
}

func (s *BookingService) My(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	return s.bookings.ListByUserFuture(ctx, userID)
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID uuid.UUID) (*model.Booking, error) {
	booking, err := s.bookings.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, fmt.Errorf("get booking: %w", err)
	}
	if booking.UserID != userID {
		return nil, ErrForbidden
	}
	if booking.Status == model.StatusCancelled {
		return booking, nil
	}
	if err = s.bookings.Cancel(ctx, bookingID); err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	booking.Status = model.StatusCancelled
	return booking, nil
}
