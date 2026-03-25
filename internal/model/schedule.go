package model

import "github.com/google/uuid"

type Schedule struct {
	ScheduleID uuid.UUID `db:"schedule_id"`
	RoomID     uuid.UUID `db:"room_id"`
	DaysOfWeek []int32   `db:"days_of_week"`
	StartTime  string    `db:"start_time"`
	EndTime    string    `db:"end_time"`
}
