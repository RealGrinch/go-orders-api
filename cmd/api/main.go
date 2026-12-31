package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/RealGrinch/go-orders-api/internal/auth"
	"github.com/RealGrinch/go-orders-api/internal/config"
	"github.com/RealGrinch/go-orders-api/internal/handler"
	"github.com/RealGrinch/go-orders-api/internal/httpserver"
	"github.com/RealGrinch/go-orders-api/internal/migrate"
	"github.com/RealGrinch/go-orders-api/internal/repository"
	"github.com/RealGrinch/go-orders-api/internal/seed"
	"github.com/RealGrinch/go-orders-api/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := newLogger(cfg.LogLevel)
	slog.SetDefault(log)
	log.Info("starting demo orders api", "env", cfg.AppEnv, "demo", true)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if cfg.MigrateOnStart {
		if err := migrate.Up(ctx, cfg.DatabaseURL); err != nil {
			return err
		}
		log.Info("migrations applied")
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	store := repository.NewStore(pool)
	if cfg.SeedOnStart {
		if err := seed.Run(ctx, store, log); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	authSvc := service.NewAuthService(repository.NewUserRepository(pool), tokens)
	customerSvc := service.NewCustomerService(repository.NewCustomerRepository(pool))
	productSvc := service.NewProductService(repository.NewProductRepository(pool))
	orderSvc := service.NewOrderService(store)

	router := handler.NewRouter(handler.Deps{
		Log:         log,
		CORSOrigins: cfg.CORSOrigins,
		Tokens:      tokens,
		Health:      handler.NewHealthHandler(store),
		Auth:        handler.NewAuthHandler(authSvc),
		Customers:   handler.NewCustomerHandler(customerSvc),
		Products:    handler.NewProductHandler(productSvc),
		Orders:      handler.NewOrderHandler(orderSvc),
	})

	srv := httpserver.New(cfg.HTTPAddr, router, log)
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Start() }()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	case err := <-errCh:
		return err
	}
}

func newLogger(level string) *slog.Logger {
	var lv slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lv}))
}
