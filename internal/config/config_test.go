package config

import (
	"testing"
	"time"
)

func TestLoadRequiresSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}

	t.Setenv("DATABASE_URL", "postgres://orders:orders@localhost:5432/orders?sslmode=disable")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET is missing")
	}

	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET is too short")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://orders:orders@localhost:5432/orders?sslmode=disable")
	t.Setenv("JWT_SECRET", "demo-only-change-me-in-production-32b")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("JWT_TTL", "2h")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("addr=%s", cfg.HTTPAddr)
	}
	if cfg.JWTTTL != 2*time.Hour {
		t.Fatalf("ttl=%s", cfg.JWTTTL)
	}
	if !cfg.MigrateOnStart {
		t.Fatal("migrate should default to true")
	}
}
