package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

func NewBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pool: pool}
}

// CreateWithLock создаёт бронь внутри транзакции с блокировкой слота.
func (r *BookingRepo) CreateWithLock(ctx context.Context, booking *model.Booking) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // tx.Rollback error is intentionally ignored in deferred cleanup

	var existingID uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT booking_id FROM bookings WHERE slot_id = $1 AND status = 'active' FOR UPDATE`,
		booking.SlotID).Scan(&existingID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("check active booking: %w", err)
	}
	if err == nil {
		return storage.ErrSlotAlreadyBooked
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO bookings (booking_id, slot_id, user_id, status, conference_link, created_at)
		 VALUES ($1, $2, $3, 'active', $4, $5)`,
		booking.BookingID, booking.SlotID, booking.UserID, booking.ConferenceLink, booking.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return storage.ErrSlotAlreadyBooked
		}
		return fmt.Errorf("insert booking: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *BookingRepo) UpdateConferenceLink(ctx context.Context, bookingID uuid.UUID, link string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE bookings SET conference_link = $1 WHERE booking_id = $2`,
		link, bookingID)
	if err != nil {
		return fmt.Errorf("update conference link: %w", err)
	}
	return nil
}

func (r *BookingRepo) List(ctx context.Context, page, pageSize int) ([]model.Booking, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx,
		`SELECT booking_id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query bookings: %w", err)
	}
	defer rows.Close()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		if scanErr := rows.Scan(
			&b.BookingID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("scan booking: %w", scanErr)
		}
		bookings = append(bookings, b)
	}
	return bookings, total, rows.Err()
}

func (r *BookingRepo) ListByUserFuture(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT b.booking_id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON b.slot_id = s.slot_id
		 WHERE b.user_id = $1 AND s.start >= NOW()
		 ORDER BY s.start`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("query user bookings: %w", err)
	}
	defer rows.Close()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		if scanErr := rows.Scan(
			&b.BookingID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan booking: %w", scanErr)
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}

func (r *BookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := r.pool.QueryRow(ctx,
		`SELECT booking_id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings WHERE booking_id = $1`,
		id).Scan(&b.BookingID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrNotFound
		}
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return &b, nil
}

func (r *BookingRepo) Cancel(ctx context.Context, bookingID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE bookings SET status = 'cancelled' WHERE booking_id = $1`,
		bookingID)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}
	return nil
}
