//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/RealGrinch/go-orders-api/internal/auth"
	"github.com/RealGrinch/go-orders-api/internal/handler"
	"github.com/RealGrinch/go-orders-api/internal/migrate"
	"github.com/RealGrinch/go-orders-api/internal/repository"
	"github.com/RealGrinch/go-orders-api/internal/seed"
	"github.com/RealGrinch/go-orders-api/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	server *httptest.Server
	client = &http.Client{Timeout: 10 * time.Second}
)

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "TEST_DATABASE_URL is required for integration tests")
		os.Exit(1)
	}

	ctx := context.Background()
	if err := migrate.Up(ctx, dsn); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `
		TRUNCATE order_items, orders, products, customers, users RESTART IDENTITY CASCADE`); err != nil {
		fmt.Fprintf(os.Stderr, "truncate: %v\n", err)
		os.Exit(1)
	}

	store := repository.NewStore(pool)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := seed.Run(ctx, store, log); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}

	tokens := auth.NewTokenManager("demo-only-change-me-in-production-32b", time.Hour)
	router := handler.NewRouter(handler.Deps{
		Log:         log,
		CORSOrigins: []string{"*"},
		Tokens:      tokens,
		Health:      handler.NewHealthHandler(store),
		Auth:        handler.NewAuthHandler(service.NewAuthService(repository.NewUserRepository(pool), tokens)),
		Customers:   handler.NewCustomerHandler(service.NewCustomerService(repository.NewCustomerRepository(pool))),
		Products:    handler.NewProductHandler(service.NewProductService(repository.NewProductRepository(pool))),
		Orders:      handler.NewOrderHandler(service.NewOrderService(store)),
	})
	server = httptest.NewServer(router)
	code := m.Run()
	server.Close()
	os.Exit(code)
}

func TestHealthAndDocs(t *testing.T) {
	resp := get(t, "/healthz", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz %d", resp.StatusCode)
	}

	resp = get(t, "/readyz", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz %d", resp.StatusCode)
	}

	resp = get(t, "/docs", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("docs %d", resp.StatusCode)
	}

	resp = get(t, "/openapi.yaml", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("openapi %d", resp.StatusCode)
	}
}

func TestAuthAndProtectedRoutes(t *testing.T) {
	resp := postJSON(t, "/api/v1/auth/login", "", map[string]string{
		"email": seed.DemoAdminEmail, "password": "wrong-password",
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	token := login(t, seed.DemoAdminEmail, seed.DemoAdminPassword)

	resp = get(t, "/api/v1/auth/me", token)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me %d", resp.StatusCode)
	}

	resp = get(t, "/api/v1/customers", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}
}

func TestProductListFilterSortPagination(t *testing.T) {
	resp := get(t, "/api/v1/products?q=lamp&in_stock=true&sort=price_cents&order=asc&page=1&per_page=10", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list products %d", resp.StatusCode)
	}
	var payload struct {
		Data []map[string]any `json:"data"`
		Meta map[string]any   `json:"meta"`
	}
	decode(t, resp, &payload)
	if len(payload.Data) == 0 {
		t.Fatal("expected seeded lamp")
	}
	if payload.Meta["page"].(float64) != 1 {
		t.Fatalf("meta=%v", payload.Meta)
	}
}

func TestAdminProductCRUDAndUserForbidden(t *testing.T) {
	admin := login(t, seed.DemoAdminEmail, seed.DemoAdminPassword)
	user := login(t, seed.DemoUserEmail, seed.DemoUserPassword)

	resp := postJSON(t, "/api/v1/products", user, map[string]any{
		"sku": "ZZZ-1", "name": "Forbidden Item", "price_cents": 100, "stock": 1,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}

	sku := "TST-" + uuid.NewString()[:8]
	resp = postJSON(t, "/api/v1/products", admin, map[string]any{
		"sku": sku, "name": "Test Fixture Lamp", "description": "integration", "price_cents": 2500, "stock": 5,
	})
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("create product %d %s", resp.StatusCode, body)
	}
	var created map[string]any
	decode(t, resp, &created)
	resp.Body.Close()
	id := created["id"].(string)

	resp = putJSON(t, "/api/v1/products/"+id, admin, map[string]any{
		"sku": sku, "name": "Test Fixture Lamp v2", "description": "updated", "price_cents": 2700, "stock": 4,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update %d", resp.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/api/v1/products/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+admin)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete %d", resp.StatusCode)
	}
}

func TestOrderFlowStockAndStatus(t *testing.T) {
	admin := login(t, seed.DemoAdminEmail, seed.DemoAdminPassword)
	user := login(t, seed.DemoUserEmail, seed.DemoUserPassword)

	resp := get(t, "/api/v1/customers?q=mira", admin)
	var customers struct {
		Data []map[string]any `json:"data"`
	}
	decode(t, resp, &customers)
	resp.Body.Close()
	if len(customers.Data) == 0 {
		t.Fatal("expected seeded customer")
	}
	customerID := customers.Data[0]["id"].(string)

	resp = get(t, "/api/v1/products?q=mug", "")
	var products struct {
		Data []map[string]any `json:"data"`
	}
	decode(t, resp, &products)
	resp.Body.Close()
	if len(products.Data) == 0 {
		t.Fatal("expected seeded mug")
	}
	productID := products.Data[0]["id"].(string)
	stockBefore := int(products.Data[0]["stock"].(float64))

	resp = postJSON(t, "/api/v1/orders", user, map[string]any{
		"customer_id": customerID,
		"notes":       "integration order",
		"items":       []map[string]any{{"product_id": productID, "quantity": 1}},
	})
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("create order %d %s", resp.StatusCode, body)
	}
	var order map[string]any
	decode(t, resp, &order)
	resp.Body.Close()
	orderID := order["id"].(string)

	resp = get(t, "/api/v1/products/"+productID, "")
	var product map[string]any
	decode(t, resp, &product)
	resp.Body.Close()
	if int(product["stock"].(float64)) != stockBefore-1 {
		t.Fatalf("stock not reserved: before=%d after=%v", stockBefore, product["stock"])
	}

	resp = patchJSON(t, "/api/v1/orders/"+orderID+"/status", user, map[string]string{"status": "confirmed"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("user confirm should be 403, got %d", resp.StatusCode)
	}

	resp = patchJSON(t, "/api/v1/orders/"+orderID+"/status", admin, map[string]string{"status": "confirmed"})
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("admin confirm %d %s", resp.StatusCode, body)
	}
	resp.Body.Close()

	resp = patchJSON(t, "/api/v1/orders/"+orderID+"/status", admin, map[string]string{"status": "cancelled"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel %d", resp.StatusCode)
	}

	resp = get(t, "/api/v1/products/"+productID, "")
	decode(t, resp, &product)
	resp.Body.Close()
	if int(product["stock"].(float64)) != stockBefore {
		t.Fatalf("stock not restored: %v", product["stock"])
	}
}

func TestValidationErrorFormat(t *testing.T) {
	resp := postJSON(t, "/api/v1/auth/register", "", map[string]string{"email": "bad", "password": "x"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Details []any  `json:"details"`
		} `json:"error"`
	}
	decode(t, resp, &body)
	if body.Error.Code != "validation_error" || len(body.Error.Details) == 0 {
		t.Fatalf("unexpected error body: %+v", body)
	}
}

func login(t *testing.T, email, password string) string {
	t.Helper()
	resp := postJSON(t, "/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("login %d %s", resp.StatusCode, body)
	}
	var payload struct {
		AccessToken string `json:"access_token"`
	}
	decode(t, resp, &payload)
	return payload.AccessToken
}

func get(t *testing.T, path, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func postJSON(t *testing.T, path, token string, payload any) *http.Response {
	t.Helper()
	return sendJSON(t, http.MethodPost, path, token, payload)
}

func putJSON(t *testing.T, path, token string, payload any) *http.Response {
	t.Helper()
	return sendJSON(t, http.MethodPut, path, token, payload)
}

func patchJSON(t *testing.T, path, token string, payload any) *http.Response {
	t.Helper()
	return sendJSON(t, http.MethodPatch, path, token, payload)
}

func sendJSON(t *testing.T, method, path, token string, payload any) *http.Response {
	t.Helper()
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decode(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatal(err)
	}
}
