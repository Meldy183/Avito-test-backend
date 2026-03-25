package model

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	RoomID      uuid.UUID  `db:"room_id"`
	Name        string     `db:"name"`
	Capacity    *int       `db:"capacity"`
	Description *string    `db:"description"`
	CreatedAt   *time.Time `db:"created_at"`
}
