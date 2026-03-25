package model

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	SlotID uuid.UUID `db:"slot_id"`
	RoomID uuid.UUID `db:"room_id"`
	Start  time.Time `db:"start"`
	End    time.Time `db:"end"`
}
