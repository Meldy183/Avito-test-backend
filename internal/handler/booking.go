package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/middleware"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
)

type BookingSvc interface {
	Create(ctx context.Context, userID, slotID uuid.UUID, createLink bool) (*model.Booking, error)
	List(ctx context.Context, page, pageSize int) ([]model.Booking, int, error)
	My(ctx context.Context, userID uuid.UUID) ([]model.Booking, error)
	Cancel(ctx context.Context, bookingID, userID uuid.UUID) (*model.Booking, error)
}

type BookingHandler struct {
	svc BookingSvc
}

func NewBookingHandler(svc BookingSvc) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleUser {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "only user role can create bookings")
		return
	}

	var req struct {
		SlotID               string `json:"slotId"`
		CreateConferenceLink bool   `json:"createConferenceLink"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}
	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid slotId")
		return
	}

	booking, err := h.svc.Create(r.Context(), claims.UserID, slotID, req.CreateConferenceLink)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSlotNotFound):
			apierr.Write(w, http.StatusNotFound, apierr.CodeSlotNotFound, "slot not found")
		case errors.Is(err, service.ErrSlotAlreadyBooked):
			apierr.Write(w, http.StatusConflict, apierr.CodeSlotBooked, "slot is already booked")
		case errors.Is(err, service.ErrSlotInPast):
			apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "cannot book a slot in the past")
		default:
			apierr.WriteInternal(w)
		}
		return
	}
	apierr.JSON(w, http.StatusCreated, map[string]any{"booking": toBookingResp(booking)})
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleAdmin {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "admin role required")
		return
	}

	page, pageSize, err := parsePagination(r)
	if err != nil || page < 1 || pageSize < 1 || pageSize > 100 {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid pagination parameters")
		return
	}

	bookings, total, err := h.svc.List(r.Context(), page, pageSize)
	if err != nil {
		apierr.WriteInternal(w)
		return
	}

	resp := make([]bookingResp, 0, len(bookings))
	for i := range bookings {
		resp = append(resp, toBookingResp(&bookings[i]))
	}
	apierr.JSON(w, http.StatusOK, map[string]any{
		"bookings": resp,
		"pagination": map[string]int{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

func (h *BookingHandler) My(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleUser {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "user role required")
		return
	}

	bookings, err := h.svc.My(r.Context(), claims.UserID)
	if err != nil {
		apierr.WriteInternal(w)
		return
	}

	resp := make([]bookingResp, 0, len(bookings))
	for i := range bookings {
		resp = append(resp, toBookingResp(&bookings[i]))
	}
	apierr.JSON(w, http.StatusOK, map[string]any{"bookings": resp})
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromCtx(r.Context())
	if claims.Role != model.RoleUser {
		apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "user role required")
		return
	}

	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingId"))
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid bookingId")
		return
	}

	booking, err := h.svc.Cancel(r.Context(), bookingID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBookingNotFound):
			apierr.Write(w, http.StatusNotFound, apierr.CodeBookingNotFound, "booking not found")
		case errors.Is(err, service.ErrForbidden):
			apierr.Write(w, http.StatusForbidden, apierr.CodeForbidden, "cannot cancel another user's booking")
		default:
			apierr.WriteInternal(w)
		}
		return
	}
	apierr.JSON(w, http.StatusOK, map[string]any{"booking": toBookingResp(booking)})
}

type bookingResp struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink *string   `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

func toBookingResp(b *model.Booking) bookingResp {
	return bookingResp{
		ID:             b.BookingID.String(),
		SlotID:         b.SlotID.String(),
		UserID:         b.UserID.String(),
		Status:         b.Status,
		ConferenceLink: b.ConferenceLink,
		CreatedAt:      b.CreatedAt,
	}
}

func parsePagination(r *http.Request) (int, int, error) {
	page := 1
	pageSize := 20
	if p := r.URL.Query().Get("page"); p != "" {
		v, e := strconv.Atoi(p)
		if e != nil {
			return 0, 0, errors.New("invalid page parameter")
		}
		page = v
	}
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		v, e := strconv.Atoi(ps)
		if e != nil {
			return 0, 0, errors.New("invalid pageSize parameter")
		}
		pageSize = v
	}
	return page, pageSize, nil
}
