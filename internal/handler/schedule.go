package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/middleware"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
)

type ScheduleSvc interface {
	Create(
		ctx context.Context, roomID uuid.UUID, days []int32, startTime, endTime string,
	) (*model.Schedule, error)
}

type ScheduleHandler struct {
	svc ScheduleSvc
}

func NewScheduleHandler(svc ScheduleSvc) *ScheduleHandler {
	return &ScheduleHandler{svc: svc}
}

func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleAdmin {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "admin role required")
		return
	}

	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid roomId")
		return
	}

	var req struct {
		DaysOfWeek []int  `json:"daysOfWeek"`
		StartTime  string `json:"startTime"`
		EndTime    string `json:"endTime"`
	}
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}

	if len(req.DaysOfWeek) == 0 {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "daysOfWeek is required")
		return
	}
	for _, d := range req.DaysOfWeek {
		if d < 1 || d > 7 {
			apierr.Write(
				w, http.StatusBadRequest, apierr.CodeInvalidRequest,
				"daysOfWeek values must be between 1 and 7",
			)
			return
		}
	}

	if !validTime(req.StartTime) || !validTime(req.EndTime) {
		apierr.Write(
			w,
			http.StatusBadRequest,
			apierr.CodeInvalidRequest,
			"startTime and endTime must be in HH:MM format",
		)
		return
	}
	start, _ := time.Parse("15:04", req.StartTime)
	end, _ := time.Parse("15:04", req.EndTime)
	if !start.Before(end) {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "startTime must be before endTime")
		return
	}

	days32 := make([]int32, len(req.DaysOfWeek))
	for i, d := range req.DaysOfWeek {
		days32[i] = int32(d) //nolint:gosec // G115: daysOfWeek values validated to be 1-7, safe conversion
	}

	sch, err := h.svc.Create(r.Context(), roomID, days32, req.StartTime, req.EndTime)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRoomNotFound):
			apierr.Write(w, http.StatusNotFound, apierr.CodeRoomNotFound, "room not found")
		case errors.Is(err, service.ErrScheduleExists):
			apierr.Write(
				w, http.StatusConflict, apierr.CodeScheduleExists,
				"schedule for this room already exists and cannot be changed",
			)
		default:
			apierr.WriteInternal(w)
		}
		return
	}
	apierr.JSON(w, http.StatusCreated, map[string]any{"schedule": toScheduleResp(sch)})
}

type scheduleResp struct {
	ID         string  `json:"id"`
	RoomID     string  `json:"roomId"`
	DaysOfWeek []int32 `json:"daysOfWeek"`
	StartTime  string  `json:"startTime"`
	EndTime    string  `json:"endTime"`
}

func toScheduleResp(s *model.Schedule) scheduleResp {
	return scheduleResp{
		ID:         s.ScheduleID.String(),
		RoomID:     s.RoomID.String(),
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}
}

func validTime(t string) bool {
	_, err := time.Parse("15:04", t)
	return err == nil
}
