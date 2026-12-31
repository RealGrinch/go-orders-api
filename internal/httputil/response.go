package httputil

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/middleware"
)

type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code      string              `json:"code"`
	Message   string              `json:"message"`
	Details   []domain.FieldError `json:"details,omitempty"`
	RequestID string              `json:"request_id,omitempty"`
}

type ListResponse[T any] struct {
	Data []T             `json:"data"`
	Meta domain.ListMeta `json:"meta"`
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("encode json response", "err", err)
	}
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message, details := mapError(err)
	if status >= 500 {
		slog.Error("request failed", "err", err, "request_id", middleware.RequestIDFrom(r.Context()))
	}
	JSON(w, status, ErrorBody{Error: ErrorDetail{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: middleware.RequestIDFrom(r.Context()),
	}})
}

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &domain.ValidationError{Fields: []domain.FieldError{{
			Field:   "body",
			Message: "must be valid JSON",
		}}}
	}
	return nil
}

func mapError(err error) (int, string, string, []domain.FieldError) {
	var verr *domain.ValidationError
	if errors.As(err, &verr) {
		return http.StatusBadRequest, "validation_error", "request validation failed", verr.Fields
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not_found", err.Error(), nil
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict, "conflict", err.Error(), nil
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, "unauthorized", "authentication required", nil
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "forbidden", "insufficient permissions", nil
	case errors.Is(err, domain.ErrInsufficientStock):
		return http.StatusConflict, "insufficient_stock", err.Error(), nil
	case errors.Is(err, domain.ErrInvalidTransition):
		return http.StatusConflict, "invalid_transition", err.Error(), nil
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, "validation_error", err.Error(), nil
	default:
		return http.StatusInternalServerError, "internal_error", "internal server error", nil
	}
}
