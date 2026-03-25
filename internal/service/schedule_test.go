package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type mockScheduleRepo struct {
	schedule *model.Schedule
	err      error
	created  *model.Schedule
}

func (m *mockScheduleRepo) Create(_ context.Context, s *model.Schedule) error {
	if m.err != nil {
		return m.err
	}
	m.created = s
	return nil
}

func (m *mockScheduleRepo) GetByRoomID(_ context.Context, _ uuid.UUID) (*model.Schedule, error) {
	return m.schedule, m.err
}

func TestScheduleService_Create_RoomNotFound(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepo{}, &mockRoomRepo{err: storage.ErrNotFound})
	_, err := svc.Create(context.Background(), uuid.New(), []int32{1, 2}, "09:00", "10:00")
	if !errors.Is(err, ErrRoomNotFound) {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestScheduleService_Create_ScheduleExists(t *testing.T) {
	room := &model.Room{RoomID: uuid.New()}
	svc := NewScheduleService(
		&mockScheduleRepo{err: storage.ErrScheduleExists},
		&mockRoomRepo{room: room},
	)
	_, err := svc.Create(context.Background(), room.RoomID, []int32{1}, "09:00", "10:00")
	if !errors.Is(err, ErrScheduleExists) {
		t.Errorf("expected ErrScheduleExists, got %v", err)
	}
}

func TestScheduleService_Create_Success(t *testing.T) {
	room := &model.Room{RoomID: uuid.New()}
	repo := &mockScheduleRepo{}
	svc := NewScheduleService(repo, &mockRoomRepo{room: room})

	sch, err := svc.Create(context.Background(), room.RoomID, []int32{1, 3, 5}, "09:00", "18:00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sch.RoomID != room.RoomID {
		t.Error("RoomID mismatch")
	}
	if len(sch.DaysOfWeek) != 3 {
		t.Errorf("got %d days, want 3", len(sch.DaysOfWeek))
	}
	if repo.created == nil {
		t.Error("Create was not called on repo")
	}
}
