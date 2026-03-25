package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/storage"
)

type mockRoomRepo struct {
	room    *model.Room
	rooms   []model.Room
	err     error
	created *model.Room
}

func (m *mockRoomRepo) Create(_ context.Context, room *model.Room) error {
	if m.err != nil {
		return m.err
	}
	m.created = room
	return nil
}

func (m *mockRoomRepo) List(_ context.Context) ([]model.Room, error) {
	return m.rooms, m.err
}

func (m *mockRoomRepo) GetByID(_ context.Context, _ uuid.UUID) (*model.Room, error) {
	return m.room, m.err
}

func TestRoomService_Create(t *testing.T) {
	repo := &mockRoomRepo{}
	svc := NewRoomService(repo)

	name := "Зал A"
	room, err := svc.Create(context.Background(), name, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Name != name {
		t.Errorf("got name %q, want %q", room.Name, name)
	}
	if room.RoomID == uuid.Nil {
		t.Error("RoomID should not be nil")
	}
	if repo.created == nil {
		t.Error("Create was not called on repo")
	}
}

func TestRoomService_Create_RepoError(t *testing.T) {
	repo := &mockRoomRepo{err: context.DeadlineExceeded}
	svc := NewRoomService(repo)
	_, err := svc.Create(context.Background(), "Room", nil, nil)
	if err == nil {
		t.Error("expected error")
	}
}

func TestRoomService_List(t *testing.T) {
	rooms := []model.Room{{RoomID: uuid.New(), Name: "A"}, {RoomID: uuid.New(), Name: "B"}}
	svc := NewRoomService(&mockRoomRepo{rooms: rooms})

	result, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("got %d rooms, want 2", len(result))
	}
}

func TestRoomService_GetByID_NotFound(t *testing.T) {
	svc := NewRoomService(&mockRoomRepo{err: storage.ErrNotFound})
	_, err := svc.GetByID(context.Background(), uuid.New())
	if !errors.Is(err, ErrRoomNotFound) {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}
