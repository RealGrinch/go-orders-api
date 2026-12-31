package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("DemoUser123!")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "DemoUser123!" {
		t.Fatal("password must be hashed")
	}
	if !CheckPassword(hash, "DemoUser123!") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("expected password mismatch")
	}
}

func TestTokenIssueAndParse(t *testing.T) {
	mgr := NewTokenManager("demo-only-change-me-in-production-32b", time.Hour)
	id := uuid.New()
	token, exp, err := mgr.Issue(id, "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || exp.Before(time.Now()) {
		t.Fatal("expected a future expiry")
	}
	claims, err := mgr.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	got, err := claims.UserID()
	if err != nil {
		t.Fatal(err)
	}
	if got != id || claims.Email != "user@example.com" || claims.Role != "user" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestTokenRejectsTampering(t *testing.T) {
	mgr := NewTokenManager("demo-only-change-me-in-production-32b", time.Hour)
	token, _, err := mgr.Issue(uuid.New(), "user@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.Parse(token + "x"); err == nil {
		t.Fatal("expected parse error")
	}
	other := NewTokenManager("another-demo-secret-value-32bytes!", time.Hour)
	if _, err := other.Parse(token); err == nil {
		t.Fatal("expected signature mismatch")
	}
}
