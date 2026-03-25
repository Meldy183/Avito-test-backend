package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/middleware"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
)

type RoomSvc interface {
	Create(ctx context.Context, name string, desc *string, capacity *int) (*model.Room, error)
	List(ctx context.Context) ([]model.Room, error)
}

type RoomHandler struct {
	svc RoomSvc
}

func NewRoomHandler(svc RoomSvc) *RoomHandler {
	return &RoomHandler{svc: svc}
}

func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleAdmin {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "admin role required")
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Capacity    *int    `json:"capacity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "name is required")
		return
	}

	room, err := h.svc.Create(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		apierr.WriteInternal(w)
		return
	}
	apierr.JSON(w, http.StatusCreated, map[string]any{"room": toRoomResp(room)})
}

func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.svc.List(r.Context())
	if err != nil {
		apierr.WriteInternal(w)
		return
	}
	resp := make([]roomResp, 0, len(rooms))
	for i := range rooms {
		resp = append(resp, toRoomResp(&rooms[i]))
	}
	apierr.JSON(w, http.StatusOK, map[string]any{"rooms": resp})
}

type roomResp struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Capacity    *int       `json:"capacity"`
	CreatedAt   *time.Time `json:"createdAt"`
}

func toRoomResp(r *model.Room) roomResp {
	return roomResp{
		ID:          r.RoomID.String(),
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
		CreatedAt:   r.CreatedAt,
	}
}
