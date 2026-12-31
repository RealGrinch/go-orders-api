# go-orders-api

**DEMO.** Portfolio sample for the service “REST API and backend in Go”. Customers, products, orders, and accounts are fictional. This repository does not describe real clients and does not include testimonials.

A small orders service: JWT register/login, product catalog, customers, orders with statuses, PostgreSQL, OpenAPI/Swagger, Docker, and CI.

Russian version: [README.md](README.md)

## What this shows a client

- Idiomatic Go 1.27 with handlers → services → repository layers
- [chi](https://github.com/go-chi/chi) HTTP router, request context, graceful shutdown
- PostgreSQL via `pgx`, goose migrations, demo seed data
- JWT access tokens, bcrypt password hashing, `admin` and `user` roles
- CRUD with filtering, sorting, and pagination
- Consistent JSON error format and proper status codes
- OpenAPI 3 and Swagger UI
- Unit tests plus integration tests against real Postgres, race detector, golangci-lint
- Multi-stage Docker image, Compose, Makefile, GitHub Actions

## Quick start

Docker and Docker Compose are required.

```bash
docker compose up --build
```

After startup:

- API: http://localhost:8080
- Swagger UI: http://localhost:8080/docs
- OpenAPI: http://localhost:8080/openapi.yaml

Demo accounts (for this sample only):

| Role | Email | Password |
| --- | --- | --- |
| admin | `admin@example.com` | `DemoAdmin123!` |
| user | `user@example.com` | `DemoUser123!` |

Stop with `docker compose down`. Postgres data lives in the `pgdata` volume.

## Architecture

```mermaid
flowchart LR
  Client[Client / curl / Swagger] --> HTTP[chi router]
  HTTP --> MW[middleware: request id, slog, JWT, CORS]
  MW --> H[handlers]
  H --> S[services]
  S --> R[repository pgx]
  R --> DB[(PostgreSQL)]
  HTTP --> Docs[OpenAPI + Swagger UI]
```

Layers:

- `cmd/api` — entrypoint, env config, signals, shutdown
- `internal/handler` — HTTP, input validation, status codes
- `internal/service` — order rules, stock, roles
- `internal/repository` — SQL
- `migrations` — database schema

Order statuses: `pending → confirmed → processing → shipped → delivered`. Cancellation is allowed before shipment; stock is restored on `cancelled`.

## Endpoints

| Method | Path | Access | Purpose |
| --- | --- | --- | --- |
| GET | `/healthz` | public | Liveness |
| GET | `/readyz` | public | Readiness + Postgres |
| GET | `/docs` | public | Swagger UI |
| GET | `/openapi.yaml` | public | Specification |
| POST | `/api/v1/auth/register` | public | Register a `user` |
| POST | `/api/v1/auth/login` | public | JWT access token |
| GET | `/api/v1/auth/me` | JWT | Current user |
| GET | `/api/v1/products` | public | List: `q`, `min_price`, `max_price`, `in_stock`, `sort`, `order`, `page`, `per_page` |
| GET | `/api/v1/products/{id}` | public | Product detail |
| POST | `/api/v1/products` | admin | Create product |
| PUT | `/api/v1/products/{id}` | admin | Update product |
| DELETE | `/api/v1/products/{id}` | admin | Delete product |
| GET | `/api/v1/customers` | JWT | List customers |
| POST | `/api/v1/customers` | JWT | Create customer |
| GET | `/api/v1/customers/{id}` | JWT | Customer detail |
| PUT | `/api/v1/customers/{id}` | JWT | Update customer |
| DELETE | `/api/v1/customers/{id}` | admin | Delete customer |
| GET | `/api/v1/orders` | JWT | List orders |
| POST | `/api/v1/orders` | JWT | Create an order and reserve stock |
| GET | `/api/v1/orders/{id}` | JWT | Order detail |
| PATCH | `/api/v1/orders/{id}/status` | JWT | Change status |

Error format:

```json
{
  "error": {
    "code": "validation_error",
    "message": "request validation failed",
    "details": [{ "field": "email", "message": "must be a valid email" }],
    "request_id": "..."
  }
}
```

## curl examples

Admin login:

```bash
curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"DemoAdmin123!"}'
```

Sample response (the token changes on every login):

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_at": "2026-12-31T18:00:00Z",
  "user": {
    "id": "<uuid>",
    "email": "admin@example.com",
    "role": "admin",
    "created_at": "2026-12-31T12:00:00Z",
    "updated_at": "2026-12-31T12:00:00Z"
  }
}
```

Filtered catalog:

```bash
curl -s 'http://localhost:8080/api/v1/products?q=lamp&in_stock=true&sort=price_cents&order=asc&page=1&per_page=10'
```

Create an order (substitute the token and UUIDs from earlier responses):

```bash
TOKEN=$(curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"DemoUser123!"}' | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')

CUSTOMER_ID=$(curl -s http://localhost:8080/api/v1/customers?q=mira \
  -H "Authorization: Bearer $TOKEN" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n1)

PRODUCT_ID=$(curl -s 'http://localhost:8080/api/v1/products?q=mug' | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n1)

curl -s http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d "{\"customer_id\":\"$CUSTOMER_ID\",\"notes\":\"Demo order\",\"items\":[{\"product_id\":\"$PRODUCT_ID\",\"quantity\":1}]}"
```

Validation error:

```bash
curl -s -o /tmp/err.json -w '%{http_code}\n' http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"bad","password":"x"}'
```

Expect HTTP `400` and `"code":"validation_error"`.

## Local development without the API image

Start Postgres only (`docker compose up postgres`) and export variables from `.env.example`.

```bash
export DATABASE_URL='postgres://orders:orders@localhost:5432/orders?sslmode=disable'
export JWT_SECRET='demo-only-change-me-in-production-32b'
export SEED_ON_START=true
make run
```

## Tests

```bash
make test-unit
# Postgres is required, for example from Compose
make test-integration
make lint
```

Integration tests read `TEST_DATABASE_URL` and exercise HTTP against real Postgres. CI starts a service container.

## Configuration

| Variable | Purpose | Example |
| --- | --- | --- |
| `DATABASE_URL` | Postgres DSN | `postgres://orders:orders@localhost:5432/orders?sslmode=disable` |
| `JWT_SECRET` | HMAC secret, ≥ 32 characters | see `.env.example` |
| `JWT_TTL` | access token lifetime | `24h` |
| `HTTP_ADDR` | HTTP bind address | `:8080` |
| `MIGRATE_ON_START` | apply goose migrations | `true` |
| `SEED_ON_START` | load demo data when the DB is empty | `true` |
| `LOG_LEVEL` | slog level | `info` |

The Compose secret is for the local demo only.

## Disclaimer

This is a demonstration project. Data is fictional. Do not reuse the demo passwords or the Compose `JWT_SECRET` in a real environment.

## Contacts

- Telegram: https://t.me/The_RealGrinch
- GitHub: https://github.com/RealGrinch

License: [MIT](LICENSE), copyright 2026 Anton Rogachev.
