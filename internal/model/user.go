package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID    uuid.UUID `db:"user_id"`
	Email     string    `db:"email"`
	Role      string    `db:"role"`
	Password  string    `db:"password"`
	CreatedAt time.Time `db:"created_at"`
}
