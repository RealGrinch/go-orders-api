package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var customerSort = map[string]string{
	"name":       "name",
	"email":      "email",
	"created_at": "created_at",
}

type CustomerRepository struct {
	db DBTX
}

func NewCustomerRepository(db DBTX) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Create(ctx context.Context, c domain.Customer) (domain.Customer, error) {
	const q = `
		INSERT INTO customers (id, name, email, phone)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, COALESCE(phone, ''), created_at, updated_at`
	created, err := scanCustomer(r.db.QueryRow(ctx, q, c.ID, c.Name, c.Email, nullIfEmpty(c.Phone)))
	if err != nil {
		if IsUniqueViolation(err) {
			return domain.Customer{}, fmt.Errorf("customer email already exists: %w", domain.ErrConflict)
		}
		return domain.Customer{}, fmt.Errorf("insert customer: %w", err)
	}
	return created, nil
}

func (r *CustomerRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Customer, error) {
	const q = `
		SELECT id, name, email, COALESCE(phone, ''), created_at, updated_at
		FROM customers WHERE id = $1`
	c, err := scanCustomer(r.db.QueryRow(ctx, q, id))
	if err != nil {
		if IsNoRows(err) {
			return domain.Customer{}, domain.ErrNotFound
		}
		return domain.Customer{}, fmt.Errorf("get customer: %w", err)
	}
	return c, nil
}

func (r *CustomerRepository) Update(ctx context.Context, c domain.Customer) (domain.Customer, error) {
	const q = `
		UPDATE customers
		SET name = $2, email = $3, phone = $4, updated_at = now()
		WHERE id = $1
		RETURNING id, name, email, COALESCE(phone, ''), created_at, updated_at`
	updated, err := scanCustomer(r.db.QueryRow(ctx, q, c.ID, c.Name, c.Email, nullIfEmpty(c.Phone)))
	if err != nil {
		if IsNoRows(err) {
			return domain.Customer{}, domain.ErrNotFound
		}
		if IsUniqueViolation(err) {
			return domain.Customer{}, fmt.Errorf("customer email already exists: %w", domain.ErrConflict)
		}
		return domain.Customer{}, fmt.Errorf("update customer: %w", err)
	}
	return updated, nil
}

func (r *CustomerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM customers WHERE id = $1`, id)
	if err != nil {
		if IsForeignKeyViolation(err) {
			return fmt.Errorf("customer has orders: %w", domain.ErrConflict)
		}
		return fmt.Errorf("delete customer: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CustomerRepository) List(ctx context.Context, f domain.CustomerFilter) ([]domain.Customer, int, error) {
	page, perPage := domain.NormalizePage(f.Page, f.PerPage)
	col, dir := domain.NormalizeSort(f.Sort, f.Order, customerSort, "created_at")

	where := []string{"TRUE"}
	args := make([]any, 0, 4)
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", len(args), len(args)))
	}
	clause := strings.Join(where, " AND ")

	var total int
	countSQL := `SELECT COUNT(*) FROM customers WHERE ` + clause
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count customers: %w", err)
	}

	args = append(args, perPage, domain.Offset(page, perPage))
	listSQL := fmt.Sprintf(`
		SELECT id, name, email, COALESCE(phone, ''), created_at, updated_at
		FROM customers
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`, clause, col, dir, len(args)-1, len(args))

	rows, err := r.db.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list customers: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Customer, 0)
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan customer: %w", err)
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func scanCustomer(row pgx.Row) (domain.Customer, error) {
	var c domain.Customer
	err := row.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
