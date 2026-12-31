package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var orderSort = map[string]string{
	"created_at":  "o.created_at",
	"total_cents": "o.total_cents",
	"status":      "o.status",
}

type OrderRepository struct {
	db DBTX
}

func NewOrderRepository(db DBTX) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) WithDB(db DBTX) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order domain.Order) (domain.Order, error) {
	const q = `
		INSERT INTO orders (id, customer_id, created_by, status, total_cents, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, customer_id, created_by, status, total_cents, notes, created_at, updated_at`
	created, err := scanOrder(r.db.QueryRow(ctx, q, order.ID, order.CustomerID, order.CreatedBy, order.Status, order.TotalCents, order.Notes))
	if err != nil {
		if IsForeignKeyViolation(err) {
			return domain.Order{}, fmt.Errorf("customer not found: %w", domain.ErrNotFound)
		}
		return domain.Order{}, fmt.Errorf("insert order: %w", err)
	}

	const itemQ = `
		INSERT INTO order_items (id, order_id, product_id, quantity, unit_price_cents)
		VALUES ($1, $2, $3, $4, $5)`
	for _, item := range order.Items {
		if _, err := r.db.Exec(ctx, itemQ, item.ID, created.ID, item.ProductID, item.Quantity, item.UnitPriceCents); err != nil {
			return domain.Order{}, fmt.Errorf("insert order item: %w", err)
		}
	}
	return r.GetByID(ctx, created.ID)
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Order, error) {
	const q = `
		SELECT id, customer_id, created_by, status, total_cents, notes, created_at, updated_at
		FROM orders WHERE id = $1`
	order, err := scanOrder(r.db.QueryRow(ctx, q, id))
	if err != nil {
		if IsNoRows(err) {
			return domain.Order{}, domain.ErrNotFound
		}
		return domain.Order{}, fmt.Errorf("get order: %w", err)
	}
	items, err := r.listItems(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	order.Items = items
	return order, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (domain.Order, error) {
	const q = `
		UPDATE orders SET status = $2, updated_at = now()
		WHERE id = $1
		RETURNING id`
	var updatedID uuid.UUID
	if err := r.db.QueryRow(ctx, q, id, status).Scan(&updatedID); err != nil {
		if IsNoRows(err) {
			return domain.Order{}, domain.ErrNotFound
		}
		return domain.Order{}, fmt.Errorf("update order status: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *OrderRepository) List(ctx context.Context, f domain.OrderFilter) ([]domain.Order, int, error) {
	page, perPage := domain.NormalizePage(f.Page, f.PerPage)
	col, dir := domain.NormalizeSort(f.Sort, f.Order, orderSort, "created_at")

	where := []string{"TRUE"}
	args := make([]any, 0, 6)
	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, fmt.Sprintf("o.status = $%d", len(args)))
	}
	if f.CustomerID != nil {
		args = append(args, *f.CustomerID)
		where = append(where, fmt.Sprintf("o.customer_id = $%d", len(args)))
	}
	if f.CreatedBy != nil {
		args = append(args, *f.CreatedBy)
		where = append(where, fmt.Sprintf("o.created_by = $%d", len(args)))
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders o WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	args = append(args, perPage, domain.Offset(page, perPage))
	listSQL := fmt.Sprintf(`
		SELECT o.id, o.customer_id, o.created_by, o.status, o.total_cents, o.notes, o.created_at, o.updated_at
		FROM orders o
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`, clause, col, dir, len(args)-1, len(args))

	rows, err := r.db.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
		ids = append(ids, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	itemsByOrder, err := r.listItemsForOrders(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range orders {
		orders[i].Items = itemsByOrder[orders[i].ID]
		if orders[i].Items == nil {
			orders[i].Items = []domain.OrderItem{}
		}
	}
	return orders, total, nil
}

func (r *OrderRepository) listItems(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error) {
	byOrder, err := r.listItemsForOrders(ctx, []uuid.UUID{orderID})
	if err != nil {
		return nil, err
	}
	items := byOrder[orderID]
	if items == nil {
		return []domain.OrderItem{}, nil
	}
	return items, nil
}

func (r *OrderRepository) listItemsForOrders(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]domain.OrderItem, error) {
	result := make(map[uuid.UUID][]domain.OrderItem, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT i.id, i.order_id, i.product_id, p.sku, p.name, i.quantity, i.unit_price_cents
		FROM order_items i
		JOIN products p ON p.id = i.product_id
		WHERE i.order_id = ANY($1)
		ORDER BY i.id`, ids)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductSKU, &item.ProductName, &item.Quantity, &item.UnitPriceCents); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		result[item.OrderID] = append(result[item.OrderID], item)
	}
	return result, rows.Err()
}

func scanOrder(row pgx.Row) (domain.Order, error) {
	var o domain.Order
	err := row.Scan(&o.ID, &o.CustomerID, &o.CreatedBy, &o.Status, &o.TotalCents, &o.Notes, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}
