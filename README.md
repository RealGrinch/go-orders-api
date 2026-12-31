# go-orders-api

**ДЕМО.** Портфолио-пример услуги «REST API и бэкенд на Go». Все клиенты, товары, заказы и учётные записи вымышлены. Репозиторий не описывает реальных заказчиков и не содержит отзывов.

Небольшой сервис заказов: регистрация и вход по JWT, каталог товаров, клиенты, заказы со статусами, PostgreSQL, OpenAPI/Swagger, Docker и CI.

English version: [README.en.md](README.en.md)

## Что это показывает заказчику

- Идиоматичный Go 1.27, слои handlers → services → repository
- HTTP-роутер [chi](https://github.com/go-chi/chi), контекст в каждом запросе, graceful shutdown
- PostgreSQL через `pgx`, миграции goose, сиды с демо-данными
- JWT (access token), bcrypt, роли `admin` и `user`
- CRUD с фильтрами, сортировкой и пагинацией
- Единый JSON-формат ошибок и корректные HTTP-коды
- OpenAPI 3 и Swagger UI
- Юнит- и интеграционные тесты на реальном Postgres, race detector, golangci-lint
- Multi-stage Docker-образ, Compose, Makefile, GitHub Actions

## Быстрый старт

Нужны Docker и Docker Compose.

```bash
docker compose up --build
```

После старта:

- API: http://localhost:8080
- Swagger UI: http://localhost:8080/docs
- OpenAPI: http://localhost:8080/openapi.yaml

Демо-учётки (только для этого примера):

| Роль | Email | Пароль |
| --- | --- | --- |
| admin | `admin@example.com` | `DemoAdmin123!` |
| user | `user@example.com` | `DemoUser123!` |

Остановка: `docker compose down`. Данные Postgres хранятся в volume `pgdata`.

## Архитектура

```mermaid
flowchart LR
  Client[Клиент / curl / Swagger] --> HTTP[chi router]
  HTTP --> MW[middleware: request id, slog, JWT, CORS]
  MW --> H[handlers]
  H --> S[services]
  S --> R[repository pgx]
  R --> DB[(PostgreSQL)]
  HTTP --> Docs[OpenAPI + Swagger UI]
```

Слои:

- `cmd/api` — точка входа, конфиг из env, сигналы, shutdown
- `internal/handler` — HTTP, валидация входа, коды ответов
- `internal/service` — правила заказов, склад, роли
- `internal/repository` — SQL
- `migrations` — схема БД

Статусы заказа: `pending → confirmed → processing → shipped → delivered`. Отмена возможна до отгрузки; склад возвращается при `cancelled`.

## Эндпоинты

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| GET | `/healthz` | публичный | Liveness |
| GET | `/readyz` | публичный | Readiness + Postgres |
| GET | `/docs` | публичный | Swagger UI |
| GET | `/openapi.yaml` | публичный | Спецификация |
| POST | `/api/v1/auth/register` | публичный | Регистрация (`user`) |
| POST | `/api/v1/auth/login` | публичный | JWT access token |
| GET | `/api/v1/auth/me` | JWT | Текущий пользователь |
| GET | `/api/v1/products` | публичный | Список: `q`, `min_price`, `max_price`, `in_stock`, `sort`, `order`, `page`, `per_page` |
| GET | `/api/v1/products/{id}` | публичный | Карточка товара |
| POST | `/api/v1/products` | admin | Создать товар |
| PUT | `/api/v1/products/{id}` | admin | Обновить товар |
| DELETE | `/api/v1/products/{id}` | admin | Удалить товар |
| GET | `/api/v1/customers` | JWT | Список клиентов |
| POST | `/api/v1/customers` | JWT | Создать клиента |
| GET | `/api/v1/customers/{id}` | JWT | Клиент |
| PUT | `/api/v1/customers/{id}` | JWT | Обновить клиента |
| DELETE | `/api/v1/customers/{id}` | admin | Удалить клиента |
| GET | `/api/v1/orders` | JWT | Список заказов |
| POST | `/api/v1/orders` | JWT | Создать заказ и зарезервировать склад |
| GET | `/api/v1/orders/{id}` | JWT | Заказ |
| PATCH | `/api/v1/orders/{id}/status` | JWT | Смена статуса |

Формат ошибки:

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

## Примеры curl

Логин администратора:

```bash
curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"DemoAdmin123!"}'
```

Пример ответа (токен каждый раз новый):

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

Каталог с фильтром:

```bash
curl -s 'http://localhost:8080/api/v1/products?q=lamp&in_stock=true&sort=price_cents&order=asc&page=1&per_page=10'
```

Создание заказа (подставьте токен и UUID из предыдущих ответов):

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

Проверка ошибки валидации:

```bash
curl -s -o /tmp/err.json -w '%{http_code}\n' http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"bad","password":"x"}'
```

Ожидается HTTP `400` и `"code":"validation_error"`.

## Локальная разработка без Docker-образа API

Поднимите только Postgres (`docker compose up postgres`) и задайте переменные из `.env.example`.

```bash
export DATABASE_URL='postgres://orders:orders@localhost:5432/orders?sslmode=disable'
export JWT_SECRET='demo-only-change-me-in-production-32b'
export SEED_ON_START=true
make run
```

## Тесты

```bash
make test-unit
# нужен Postgres, например из Compose
make test-integration
make lint
```

Интеграционные тесты читают `TEST_DATABASE_URL` и гоняют HTTP против реального Postgres. CI поднимает service container.

## Конфигурация

| Переменная | Назначение | Пример |
| --- | --- | --- |
| `DATABASE_URL` | DSN Postgres | `postgres://orders:orders@localhost:5432/orders?sslmode=disable` |
| `JWT_SECRET` | HMAC-секрет, ≥ 32 символов | см. `.env.example` |
| `JWT_TTL` | срок access token | `24h` |
| `HTTP_ADDR` | адрес HTTP | `:8080` |
| `MIGRATE_ON_START` | применить goose | `true` |
| `SEED_ON_START` | загрузить демо-данные, если БД пустая | `true` |
| `LOG_LEVEL` | slog | `info` |

Секрет в Compose — только для локального демо.

## Дисклеймер

Это демонстрационный проект. Данные вымышлены. Не используйте демо-пароли и `JWT_SECRET` из Compose в реальном контуре.

## Контакты

- Telegram: https://t.me/The_RealGrinch
- GitHub: https://github.com/RealGrinch

Лицензия: [MIT](LICENSE), copyright 2026 Anton Rogachev.
