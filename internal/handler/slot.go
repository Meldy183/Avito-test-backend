package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
)

type SlotSvc interface {
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error)
}

type SlotHandler struct {
	svc SlotSvc
}

func NewSlotHandler(svc SlotSvc) *SlotHandler {
	return &SlotHandler{svc: svc}
}

func (h *SlotHandler) List(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid roomId")
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "date is required")
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "date must be in YYYY-MM-DD format")
		return
	}

	slots, err := h.svc.ListAvailable(r.Context(), roomID, date)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			apierr.Write(w, http.StatusNotFound, apierr.CodeRoomNotFound, "room not found")
			return
		}
		apierr.WriteInternal(w)
		return
	}

	resp := make([]slotResp, 0, len(slots))
	for i := range slots {
		resp = append(resp, toSlotResp(&slots[i]))
	}
	apierr.JSON(w, http.StatusOK, map[string]any{"slots": resp})
}

type slotResp struct {
	ID     string    `json:"id"`
	RoomID string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

func toSlotResp(s *model.Slot) slotResp {
	return slotResp{
		ID:     s.SlotID.String(),
		RoomID: s.RoomID.String(),
		Start:  s.Start,
		End:    s.End,
	}
}
