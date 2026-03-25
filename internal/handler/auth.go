package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
)

type AuthSvc interface {
	DummyLogin(ctx context.Context, role string) (string, error)
	Register(ctx context.Context, email, password, role string) (*model.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type AuthHandler struct {
	svc AuthSvc
}

func NewAuthHandler(svc AuthSvc) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}
	if req.Role != model.RoleAdmin && req.Role != model.RoleUser {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "role must be admin or user")
		return
	}

	token, err := h.svc.DummyLogin(r.Context(), req.Role)
	if err != nil {
		apierr.WriteInternal(w)
		return
	}
	apierr.JSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "email and password are required")
		return
	}
	if !strings.Contains(req.Email, "@") {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid email format")
		return
	}
	if req.Role != model.RoleAdmin && req.Role != model.RoleUser {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "role must be admin or user")
		return
	}

	user, err := h.svc.Register(r.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "email already taken")
			return
		}
		apierr.WriteInternal(w)
		return
	}
	apierr.JSON(w, http.StatusCreated, map[string]any{"user": toUserResp(user)})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		apierr.Write(w, http.StatusBadRequest, apierr.CodeInvalidRequest, "email and password are required")
		return
	}

	token, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			apierr.Write(w, http.StatusUnauthorized, apierr.CodeUnauthorized, "invalid credentials")
			return
		}
		apierr.WriteInternal(w)
		return
	}
	apierr.JSON(w, http.StatusOK, map[string]string{"token": token})
}

type userResp struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt *time.Time `json:"createdAt"`
}

func toUserResp(u *model.User) userResp {
	return userResp{
		ID:        u.UserID.String(),
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: &u.CreatedAt,
	}
}
