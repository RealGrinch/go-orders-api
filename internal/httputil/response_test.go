package httputil

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RealGrinch/go-orders-api/internal/domain"
)

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrNotFound, http.StatusNotFound, "not_found"},
		{domain.ErrConflict, http.StatusConflict, "conflict"},
		{domain.ErrUnauthorized, http.StatusUnauthorized, "unauthorized"},
		{domain.ErrForbidden, http.StatusForbidden, "forbidden"},
		{domain.ErrInsufficientStock, http.StatusConflict, "insufficient_stock"},
		{domain.ErrInvalidTransition, http.StatusConflict, "invalid_transition"},
		{errors.New("boom"), http.StatusInternalServerError, "internal_error"},
		{&domain.ValidationError{Fields: []domain.FieldError{{Field: "email", Message: "is required"}}}, http.StatusBadRequest, "validation_error"},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		Error(rec, req, tc.err)
		if rec.Code != tc.status {
			t.Fatalf("%v: status %d", tc.err, rec.Code)
		}
		var body ErrorBody
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Error.Code != tc.code {
			t.Fatalf("%v: code %s", tc.err, body.Error.Code)
		}
	}
}
