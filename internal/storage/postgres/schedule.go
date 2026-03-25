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

type ScheduleRepo struct {
	pool *pgxpool.Pool
}

func NewScheduleRepo(pool *pgxpool.Pool) *ScheduleRepo {
	return &ScheduleRepo{pool: pool}
}

func (r *ScheduleRepo) Create(ctx context.Context, s *model.Schedule) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO schedules (schedule_id, room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4, $5)`,
		s.ScheduleID, s.RoomID, s.DaysOfWeek, s.StartTime, s.EndTime)
	if err != nil {
		if isUniqueViolation(err) {
			return storage.ErrScheduleExists
		}
		return fmt.Errorf("insert schedule: %w", err)
	}
	return nil
}

func (r *ScheduleRepo) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error) {
	var s model.Schedule
	err := r.pool.QueryRow(ctx,
		`SELECT schedule_id, room_id, days_of_week, start_time, end_time
		 FROM schedules WHERE room_id = $1`,
		roomID).Scan(&s.ScheduleID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrNotFound
		}
		return nil, fmt.Errorf("get schedule: %w", err)
	}
	return &s, nil
}
