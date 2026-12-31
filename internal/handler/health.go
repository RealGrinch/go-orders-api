package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/RealGrinch/go-orders-api/internal/httputil"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db Pinger
}

func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	httputil.JSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"demo":   true,
	})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		httputil.JSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "unavailable",
			"demo":   true,
		})
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]any{
		"status": "ready",
		"demo":   true,
	})
}
