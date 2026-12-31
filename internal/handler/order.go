package handler

import (
	"net/http"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/httputil"
	"github.com/RealGrinch/go-orders-api/internal/middleware"
	"github.com/RealGrinch/go-orders-api/internal/service"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r.Context())
	if !ok {
		httputil.Error(w, r, domain.ErrUnauthorized)
		return
	}
	customerID, err := queryUUIDPtr(r, "customer_id")
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	items, meta, err := h.svc.List(r.Context(), domain.OrderFilter{
		Status:     r.URL.Query().Get("status"),
		CustomerID: customerID,
		Sort:       r.URL.Query().Get("sort"),
		Order:      r.URL.Query().Get("order"),
		Page:       queryInt(r, "page", 1),
		PerPage:    queryInt(r, "per_page", 20),
	}, userID, middleware.RoleFrom(r.Context()))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, httputil.ListResponse[domain.Order]{Data: items, Meta: meta})
}

func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r.Context())
	if !ok {
		httputil.Error(w, r, domain.ErrUnauthorized)
		return
	}
	id, ok := parseUUIDParam(w, r)
	if !ok {
		return
	}
	item, err := h.svc.Get(r.Context(), id, userID, middleware.RoleFrom(r.Context()))
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, item)
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r.Context())
	if !ok {
		httputil.Error(w, r, domain.ErrUnauthorized)
		return
	}
	var in service.CreateOrderInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.Error(w, r, err)
		return
	}
	item, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, item)
}

func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r.Context())
	if !ok {
		httputil.Error(w, r, domain.ErrUnauthorized)
		return
	}
	id, ok := parseUUIDParam(w, r)
	if !ok {
		return
	}
	var in service.UpdateStatusInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.Error(w, r, err)
		return
	}
	item, err := h.svc.UpdateStatus(r.Context(), id, userID, middleware.RoleFrom(r.Context()), in)
	if err != nil {
		httputil.Error(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, item)
}
