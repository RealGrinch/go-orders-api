package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var productSort = map[string]string{
	"name":        "name",
	"price_cents": "price_cents",
	"stock":       "stock",
	"created_at":  "created_at",
}

type ProductRepository struct {
	db DBTX
}

func NewProductRepository(db DBTX) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) WithDB(db DBTX) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	const q = `
		INSERT INTO products (id, sku, name, description, price_cents, stock)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, sku, name, description, price_cents, stock, created_at, updated_at`
	created, err := scanProduct(r.db.QueryRow(ctx, q, p.ID, p.SKU, p.Name, p.Description, p.PriceCents, p.Stock))
	if err != nil {
		if IsUniqueViolation(err) {
			return domain.Product{}, fmt.Errorf("sku already exists: %w", domain.ErrConflict)
		}
		return domain.Product{}, fmt.Errorf("insert product: %w", err)
	}
	return created, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	const q = `
		SELECT id, sku, name, description, price_cents, stock, created_at, updated_at
		FROM products WHERE id = $1`
	p, err := scanProduct(r.db.QueryRow(ctx, q, id))
	if err != nil {
		if IsNoRows(err) {
			return domain.Product{}, domain.ErrNotFound
		}
		return domain.Product{}, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	const q = `
		SELECT id, sku, name, description, price_cents, stock, created_at, updated_at
		FROM products WHERE id = $1 FOR UPDATE`
	p, err := scanProduct(r.db.QueryRow(ctx, q, id))
	if err != nil {
		if IsNoRows(err) {
			return domain.Product{}, domain.ErrNotFound
		}
		return domain.Product{}, fmt.Errorf("lock product: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p domain.Product) (domain.Product, error) {
	const q = `
		UPDATE products
		SET sku = $2, name = $3, description = $4, price_cents = $5, stock = $6, updated_at = now()
		WHERE id = $1
		RETURNING id, sku, name, description, price_cents, stock, created_at, updated_at`
	updated, err := scanProduct(r.db.QueryRow(ctx, q, p.ID, p.SKU, p.Name, p.Description, p.PriceCents, p.Stock))
	if err != nil {
		if IsNoRows(err) {
			return domain.Product{}, domain.ErrNotFound
		}
		if IsUniqueViolation(err) {
			return domain.Product{}, fmt.Errorf("sku already exists: %w", domain.ErrConflict)
		}
		return domain.Product{}, fmt.Errorf("update product: %w", err)
	}
	return updated, nil
}

func (r *ProductRepository) AdjustStock(ctx context.Context, id uuid.UUID, delta int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE products
		SET stock = stock + $2, updated_at = now()
		WHERE id = $1 AND stock + $2 >= 0`, id, delta)
	if err != nil {
		return fmt.Errorf("adjust stock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrInsufficientStock
	}
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		if IsForeignKeyViolation(err) {
			return fmt.Errorf("product is referenced by orders: %w", domain.ErrConflict)
		}
		return fmt.Errorf("delete product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProductRepository) List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error) {
	page, perPage := domain.NormalizePage(f.Page, f.PerPage)
	col, dir := domain.NormalizeSort(f.Sort, f.Order, productSort, "created_at")

	where := []string{"TRUE"}
	args := make([]any, 0, 8)
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR sku ILIKE $%d)", len(args), len(args)))
	}
	if f.MinPrice != nil {
		args = append(args, *f.MinPrice)
		where = append(where, fmt.Sprintf("price_cents >= $%d", len(args)))
	}
	if f.MaxPrice != nil {
		args = append(args, *f.MaxPrice)
		where = append(where, fmt.Sprintf("price_cents <= $%d", len(args)))
	}
	if f.InStock != nil {
		if *f.InStock {
			where = append(where, "stock > 0")
		} else {
			where = append(where, "stock = 0")
		}
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	args = append(args, perPage, domain.Offset(page, perPage))
	listSQL := fmt.Sprintf(`
		SELECT id, sku, name, description, price_cents, stock, created_at, updated_at
		FROM products
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`, clause, col, dir, len(args)-1, len(args))

	rows, err := r.db.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}
