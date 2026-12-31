package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/middleware"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Deps struct {
	Log         *slog.Logger
	CORSOrigins []string
	Tokens      middleware.TokenParser
	Health      *HealthHandler
	Auth        *AuthHandler
	Customers   *CustomerHandler
	Products    *ProductHandler
	Orders      *OrderHandler
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(d.Log))
	r.Use(middleware.Logger(d.Log))
	r.Use(middleware.CORS(d.CORSOrigins))
	r.Use(chimw.Timeout(15 * time.Second))

	r.Get("/", Root)
	r.Get("/healthz", d.Health.Live)
	r.Get("/readyz", d.Health.Ready)
	r.Get("/openapi.yaml", OpenAPISpec)
	r.Get("/docs", SwaggerUI)
	r.Get("/docs/", SwaggerUI)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", d.Auth.Register)
		r.Post("/auth/login", d.Auth.Login)

		r.Get("/products", d.Products.List)
		r.Get("/products/{id}", d.Products.Get)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(d.Tokens))
			r.Get("/auth/me", d.Auth.Me)

			r.Get("/customers", d.Customers.List)
			r.Post("/customers", d.Customers.Create)
			r.Get("/customers/{id}", d.Customers.Get)
			r.Put("/customers/{id}", d.Customers.Update)

			r.Get("/orders", d.Orders.List)
			r.Post("/orders", d.Orders.Create)
			r.Get("/orders/{id}", d.Orders.Get)
			r.Patch("/orders/{id}/status", d.Orders.UpdateStatus)

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(domain.RoleAdmin))
				r.Post("/products", d.Products.Create)
				r.Put("/products/{id}", d.Products.Update)
				r.Delete("/products/{id}", d.Products.Delete)
				r.Delete("/customers/{id}", d.Customers.Delete)
			})
		})
	})

	return r
}
