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

type RoomRepo struct {
	pool *pgxpool.Pool
}

func NewRoomRepo(pool *pgxpool.Pool) *RoomRepo {
	return &RoomRepo{pool: pool}
}

func (r *RoomRepo) Create(ctx context.Context, room *model.Room) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO rooms (room_id, name, description, capacity, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		room.RoomID, room.Name, room.Description, room.Capacity, room.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert room: %w", err)
	}
	return nil
}

func (r *RoomRepo) List(ctx context.Context) ([]model.Room, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT room_id, name, description, capacity, created_at FROM rooms ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	var rooms []model.Room
	for rows.Next() {
		var room model.Room
		if scanErr := rows.Scan(
			&room.RoomID,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan room: %w", scanErr)
		}
		rooms = append(rooms, room)
	}
	return rooms, rows.Err()
}

func (r *RoomRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Room, error) {
	var room model.Room
	err := r.pool.QueryRow(ctx,
		`SELECT room_id, name, description, capacity, created_at FROM rooms WHERE room_id = $1`,
		id).Scan(&room.RoomID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrNotFound
		}
		return nil, fmt.Errorf("get room: %w", err)
	}
	return &room, nil
}
