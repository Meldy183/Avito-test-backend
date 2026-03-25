package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type ScheduleRepo interface {
	Create(ctx context.Context, s *model.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error)
}

type ScheduleService struct {
	schedules ScheduleRepo
	rooms     RoomRepo
}

func NewScheduleService(schedules ScheduleRepo, rooms RoomRepo) *ScheduleService {
	return &ScheduleService{schedules: schedules, rooms: rooms}
}

func (s *ScheduleService) Create(
	ctx context.Context, roomID uuid.UUID, days []int32, startTime, endTime string,
) (*model.Schedule, error) {
	if _, err := s.rooms.GetByID(ctx, roomID); err != nil {
		if isNotFound(err) {
			return nil, ErrRoomNotFound
		}
		return nil, fmt.Errorf("get room: %w", err)
	}

	sch := &model.Schedule{
		ScheduleID: uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: days,
		StartTime:  startTime,
		EndTime:    endTime,
	}
	if err := s.schedules.Create(ctx, sch); err != nil {
		if errors.Is(err, storage.ErrScheduleExists) {
			return nil, ErrScheduleExists
		}
		return nil, fmt.Errorf("create schedule: %w", err)
	}
	return sch, nil
}
