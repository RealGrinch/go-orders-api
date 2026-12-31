package domain

import "testing"

func TestNormalizePage(t *testing.T) {
	page, perPage := NormalizePage(0, 0)
	if page != 1 || perPage != 20 {
		t.Fatalf("got page=%d perPage=%d", page, perPage)
	}
	_, perPage = NormalizePage(2, 500)
	if perPage != MaxPerPage {
		t.Fatalf("expected max per page, got %d", perPage)
	}
}

func TestTotalPages(t *testing.T) {
	if TotalPages(0, 20) != 0 {
		t.Fatal("empty list should have 0 pages")
	}
	if TotalPages(21, 20) != 2 {
		t.Fatal("expected 2 pages")
	}
}

func TestCanTransition(t *testing.T) {
	if !CanTransition(OrderStatusPending, OrderStatusConfirmed) {
		t.Fatal("pending -> confirmed should be allowed")
	}
	if CanTransition(OrderStatusDelivered, OrderStatusCancelled) {
		t.Fatal("delivered -> cancelled should be rejected")
	}
	if CanTransition(OrderStatusPending, OrderStatusShipped) {
		t.Fatal("pending -> shipped should be rejected")
	}
}

func TestNormalizeSort(t *testing.T) {
	allowed := map[string]string{"name": "name", "created_at": "created_at"}
	col, dir := NormalizeSort("unknown", "sideways", allowed, "created_at")
	if col != "created_at" || dir != "desc" {
		t.Fatalf("got %s %s", col, dir)
	}
	col, dir = NormalizeSort("name", "asc", allowed, "created_at")
	if col != "name" || dir != "asc" {
		t.Fatalf("got %s %s", col, dir)
	}
}
