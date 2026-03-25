package storage

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrScheduleExists    = errors.New("schedule already exists")
	ErrEmailTaken        = errors.New("email already taken")
)
