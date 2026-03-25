package apierr

import (
	"encoding/json"
	"net/http"
)

const (
	CodeInvalidRequest  = "INVALID_REQUEST"
	CodeUnauthorized    = "UNAUTHORIZED"
	CodeNotFound        = "NOT_FOUND"
	CodeRoomNotFound    = "ROOM_NOT_FOUND"
	CodeSlotNotFound    = "SLOT_NOT_FOUND"
	CodeSlotBooked      = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound = "BOOKING_NOT_FOUND"
	CodeForbidden       = "FORBIDDEN"
	CodeScheduleExists  = "SCHEDULE_EXISTS"
	CodeInternal        = "INTERNAL_ERROR"
)

type errBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errResponse struct {
	Error errBody `json:"error"`
}

func Write(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errResponse{Error: errBody{Code: code, Message: message}})
}

func WriteInternal(w http.ResponseWriter) {
	Write(w, http.StatusInternalServerError, CodeInternal, "internal server error")
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
