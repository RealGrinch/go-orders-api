package service

import (
	"context"
	"testing"
	"time"

	"github.com/RealGrinch/go-orders-api/internal/auth"
	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/google/uuid"
)

type memUsers struct {
	byEmail map[string]domain.User
	byID    map[uuid.UUID]domain.User
}

func newMemUsers() *memUsers {
	return &memUsers{byEmail: map[string]domain.User{}, byID: map[uuid.UUID]domain.User{}}
}

func (m *memUsers) Create(_ context.Context, user domain.User) (domain.User, error) {
	if _, ok := m.byEmail[user.Email]; ok {
		return domain.User{}, domain.ErrConflict
	}
	user.CreatedAt = time.Now().UTC()
	user.UpdatedAt = user.CreatedAt
	m.byEmail[user.Email] = user
	m.byID[user.ID] = user
	return user, nil
}

func (m *memUsers) GetByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *memUsers) GetByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func TestAuthRegisterLoginAndMe(t *testing.T) {
	svc := NewAuthService(newMemUsers(), auth.NewTokenManager("demo-only-change-me-in-production-32b", time.Hour))
	ctx := context.Background()

	reg, err := svc.Register(ctx, RegisterInput{Email: "Demo.Buyer@example.com", Password: "DemoUser123!"})
	if err != nil {
		t.Fatal(err)
	}
	if reg.User.Email != "demo.buyer@example.com" || reg.User.Role != domain.RoleUser {
		t.Fatalf("unexpected user: %+v", reg.User)
	}
	if reg.AccessToken == "" {
		t.Fatal("expected token")
	}

	if _, err := svc.Register(ctx, RegisterInput{Email: "demo.buyer@example.com", Password: "DemoUser123!"}); err == nil {
		t.Fatal("expected conflict")
	}

	login, err := svc.Login(ctx, LoginInput{Email: "demo.buyer@example.com", Password: "DemoUser123!"})
	if err != nil {
		t.Fatal(err)
	}
	if login.User.ID != reg.User.ID {
		t.Fatal("login user mismatch")
	}

	if _, err := svc.Login(ctx, LoginInput{Email: "demo.buyer@example.com", Password: "wrong-pass"}); err == nil {
		t.Fatal("expected invalid credentials")
	}

	me, err := svc.Me(ctx, reg.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if me.Email != reg.User.Email {
		t.Fatal("me mismatch")
	}
}

func TestAuthRegisterValidation(t *testing.T) {
	svc := NewAuthService(newMemUsers(), auth.NewTokenManager("demo-only-change-me-in-production-32b", time.Hour))
	if _, err := svc.Register(context.Background(), RegisterInput{Email: "bad", Password: "short"}); err == nil {
		t.Fatal("expected validation error")
	}
}
