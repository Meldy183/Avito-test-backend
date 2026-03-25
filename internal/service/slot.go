package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type SlotRepo interface {
	BulkUpsert(ctx context.Context, slots []model.Slot) error
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Slot, error)
}

type SlotService struct {
	slots     SlotRepo
	schedules ScheduleRepo
	rooms     RoomRepo
}

func NewSlotService(slots SlotRepo, schedules ScheduleRepo, rooms RoomRepo) *SlotService {
	return &SlotService{slots: slots, schedules: schedules, rooms: rooms}
}

func (s *SlotService) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	if _, err := s.rooms.GetByID(ctx, roomID); err != nil {
		if isNotFound(err) {
			return nil, ErrRoomNotFound
		}
		return nil, fmt.Errorf("get room: %w", err)
	}

	schedule, err := s.schedules.GetByRoomID(ctx, roomID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return []model.Slot{}, nil
		}
		return nil, fmt.Errorf("get schedule: %w", err)
	}

	if !containsDay(schedule.DaysOfWeek, isoWeekday(date)) {
		return []model.Slot{}, nil
	}

	slots, err := generateSlots(roomID, schedule, date)
	if err != nil {
		return nil, fmt.Errorf("generate slots: %w", err)
	}
	if err = s.slots.BulkUpsert(ctx, slots); err != nil {
		return nil, fmt.Errorf("upsert slots: %w", err)
	}

	return s.slots.ListAvailable(ctx, roomID, date)
}

const (
	slotDuration = 30 * time.Minute
	isoSunday    = int32(7)
)

func isoWeekday(t time.Time) int32 {
	wd := int32(t.Weekday()) //nolint:gosec // G115: weekday is always 0-6, safe to convert to int32
	if wd == 0 {
		return isoSunday
	}
	return wd
}

func containsDay(days []int32, day int32) bool {
	return slices.Contains(days, day)
}

func generateSlots(roomID uuid.UUID, schedule *model.Schedule, date time.Time) ([]model.Slot, error) {
	startParsed, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		return nil, fmt.Errorf("parse start_time: %w", err)
	}
	endParsed, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		return nil, fmt.Errorf("parse end_time: %w", err)
	}

	y, m, d := date.Date()
	slotStart := time.Date(y, m, d, startParsed.Hour(), startParsed.Minute(), 0, 0, time.UTC)
	slotEnd := time.Date(y, m, d, endParsed.Hour(), endParsed.Minute(), 0, 0, time.UTC)

	var slots []model.Slot
	for t := slotStart; t.Before(slotEnd); t = t.Add(slotDuration) {
		slots = append(slots, model.Slot{
			SlotID: deterministicSlotUUID(roomID, t),
			RoomID: roomID,
			Start:  t,
			End:    t.Add(slotDuration),
		})
	}
	return slots, nil
}

func deterministicSlotUUID(roomID uuid.UUID, start time.Time) uuid.UUID {
	key := roomID.String() + "|" + start.UTC().Format(time.RFC3339)
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(key))
}
