package model

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	BookingID      uuid.UUID `db:"booking_id"`
	SlotID         uuid.UUID `db:"slot_id"`
	UserID         uuid.UUID `db:"user_id"`
	Status         string    `db:"status"`
	ConferenceLink *string   `db:"conference_link"`
	CreatedAt      time.Time `db:"created_at"`
}
