package service

import "errors"

var (
	ErrRoomNotFound       = errors.New("room not found")
	ErrSlotNotFound       = errors.New("slot not found")
	ErrBookingNotFound    = errors.New("booking not found")
	ErrSlotAlreadyBooked  = errors.New("slot already booked")
	ErrScheduleExists     = errors.New("schedule already exists")
	ErrEmailTaken         = errors.New("email already taken")
	ErrSlotInPast         = errors.New("slot is in the past")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidRole        = errors.New("invalid role")
	ErrInvalidCredentials = errors.New("invalid credentials")
)
