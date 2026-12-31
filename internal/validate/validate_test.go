package validate

import (
	"errors"
	"testing"

	"github.com/RealGrinch/go-orders-api/internal/domain"
)

type sample struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required,min=2"`
}

func TestStructOK(t *testing.T) {
	if err := Struct(sample{Email: "mira.solenne@example.com", Name: "Mira"}); err != nil {
		t.Fatal(err)
	}
}

func TestStructValidationError(t *testing.T) {
	err := Struct(sample{Email: "not-an-email", Name: "A"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var verr *domain.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if len(verr.Fields) < 2 {
		t.Fatalf("expected field errors, got %+v", verr.Fields)
	}
}
