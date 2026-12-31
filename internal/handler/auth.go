package handler

import (
	"net/http"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/httputil"
	"github.com/RealGrinch/go-orders-api/internal/middleware"
	"github.com/RealGrinch/go-orders-api/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in service.RegisterInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.Error(w, r, err)
		return
	}
	result, err := h.svc.Register(r.Context(), in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, result)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in service.LoginInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.Error(w, r, err)
		return
	}
	result, err := h.svc.Login(r.Context(), in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r.Context())
	if !ok {
		httputil.Error(w, r, domain.ErrUnauthorized)
		return
	}
	user, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, user)
}
