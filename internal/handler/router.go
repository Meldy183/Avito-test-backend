package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/middleware"
)

func NewRouter(
	jwtSecret string,
	auth *AuthHandler,
	rooms *RoomHandler,
	schedules *ScheduleHandler,
	slots *SlotHandler,
	bookings *BookingHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)

	r.Get("/_info", Info)

	r.Post("/dummyLogin", auth.DummyLogin)
	r.Post("/register", auth.Register)
	r.Post("/login", auth.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtSecret))

		r.Get("/rooms/list", rooms.List)
		r.Post("/rooms/create", rooms.Create)

		r.Post("/rooms/{roomId}/schedule/create", schedules.Create)
		r.Get("/rooms/{roomId}/slots/list", slots.List)

		r.Post("/bookings/create", bookings.Create)
		r.Get("/bookings/list", bookings.List)
		r.Get("/bookings/my", bookings.My)
		r.Post("/bookings/{bookingId}/cancel", bookings.Cancel)
	})

	return r
}
