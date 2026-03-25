package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type SlotRepo struct {
	pool *pgxpool.Pool
}

func NewSlotRepo(pool *pgxpool.Pool) *SlotRepo {
	return &SlotRepo{pool: pool}
}

func (r *SlotRepo) BulkUpsert(ctx context.Context, slots []model.Slot) error {
	if len(slots) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, slot := range slots {
		batch.Queue(
			`INSERT INTO slots (slot_id, room_id, start, "end") VALUES ($1, $2, $3, $4)
			 ON CONFLICT (slot_id) DO NOTHING`,
			slot.SlotID, slot.RoomID, slot.Start, slot.End)
	}
	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()
	for range slots {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("upsert slot: %w", err)
		}
	}
	return nil
}

func (r *SlotRepo) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, 1)

	rows, err := r.pool.Query(ctx,
		`SELECT slot_id, room_id, start, "end"
		 FROM slots
		 WHERE room_id = $1 AND start >= $2 AND start < $3
		   AND NOT EXISTS (
		       SELECT 1 FROM bookings b
		       WHERE b.slot_id = slots.slot_id AND b.status = 'active'
		   )
		 ORDER BY start`,
		roomID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("query slots: %w", err)
	}
	defer rows.Close()

	var result []model.Slot
	for rows.Next() {
		var s model.Slot
		if scanErr := rows.Scan(&s.SlotID, &s.RoomID, &s.Start, &s.End); scanErr != nil {
			return nil, fmt.Errorf("scan slot: %w", scanErr)
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *SlotRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Slot, error) {
	var s model.Slot
	err := r.pool.QueryRow(ctx,
		`SELECT slot_id, room_id, start, "end" FROM slots WHERE slot_id = $1`,
		id).Scan(&s.SlotID, &s.RoomID, &s.Start, &s.End)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrNotFound
		}
		return nil, fmt.Errorf("get slot: %w", err)
	}
	return &s, nil
}
