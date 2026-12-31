package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/repository"
	"github.com/RealGrinch/go-orders-api/internal/validate"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	store     *repository.Store
	orders    *repository.OrderRepository
	products  *repository.ProductRepository
	customers *repository.CustomerRepository
}

func NewOrderService(store *repository.Store) *OrderService {
	return &OrderService{
		store:     store,
		orders:    repository.NewOrderRepository(store.Pool()),
		products:  repository.NewProductRepository(store.Pool()),
		customers: repository.NewCustomerRepository(store.Pool()),
	}
}

type CreateOrderInput struct {
	CustomerID uuid.UUID                     `json:"customer_id" validate:"required"`
	Notes      string                        `json:"notes" validate:"max=500"`
	Items      []domain.CreateOrderItemInput `json:"items" validate:"required,min=1,dive"`
}

type UpdateStatusInput struct {
	Status string `json:"status" validate:"required,oneof=pending confirmed processing shipped delivered cancelled"`
}

func (s *OrderService) Create(ctx context.Context, actorID uuid.UUID, in CreateOrderInput) (domain.Order, error) {
	in.Notes = strings.TrimSpace(in.Notes)
	if err := validate.Struct(in); err != nil {
		return domain.Order{}, err
	}

	var created domain.Order
	err := s.store.WithTx(ctx, func(tx pgx.Tx) error {
		customers := repository.NewCustomerRepository(tx)
		products := s.products.WithDB(tx)
		orders := s.orders.WithDB(tx)

		if _, err := customers.GetByID(ctx, in.CustomerID); err != nil {
			return err
		}

		items := make([]domain.OrderItem, 0, len(in.Items))
		var total int64
		seen := make(map[uuid.UUID]struct{}, len(in.Items))
		for _, line := range in.Items {
			if _, dup := seen[line.ProductID]; dup {
				return &domain.ValidationError{Fields: []domain.FieldError{{
					Field:   "items",
					Message: "duplicate product_id in items",
				}}}
			}
			seen[line.ProductID] = struct{}{}

			product, err := products.GetByIDForUpdate(ctx, line.ProductID)
			if err != nil {
				return err
			}
			if product.Stock < line.Quantity {
				return fmt.Errorf("%s: %w", product.SKU, domain.ErrInsufficientStock)
			}
			if err := products.AdjustStock(ctx, product.ID, -line.Quantity); err != nil {
				return err
			}
			items = append(items, domain.OrderItem{
				ID:             uuid.New(),
				ProductID:      product.ID,
				Quantity:       line.Quantity,
				UnitPriceCents: product.PriceCents,
			})
			total += product.PriceCents * int64(line.Quantity)
		}

		order, err := orders.Create(ctx, domain.Order{
			ID:         uuid.New(),
			CustomerID: in.CustomerID,
			CreatedBy:  &actorID,
			Status:     domain.OrderStatusPending,
			TotalCents: total,
			Notes:      in.Notes,
			Items:      items,
		})
		if err != nil {
			return err
		}
		created = order
		return nil
	})
	return created, err
}

func (s *OrderService) Get(ctx context.Context, id uuid.UUID, actorID uuid.UUID, role string) (domain.Order, error) {
	order, err := s.orders.GetByID(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	if role != domain.RoleAdmin && (order.CreatedBy == nil || *order.CreatedBy != actorID) {
		return domain.Order{}, domain.ErrForbidden
	}
	return order, nil
}

func (s *OrderService) List(ctx context.Context, f domain.OrderFilter, actorID uuid.UUID, role string) ([]domain.Order, domain.ListMeta, error) {
	if role != domain.RoleAdmin {
		f.CreatedBy = &actorID
	}
	if f.Status != "" && !domain.ValidOrderStatus(f.Status) {
		return nil, domain.ListMeta{}, &domain.ValidationError{Fields: []domain.FieldError{{
			Field:   "status",
			Message: "must be a valid order status",
		}}}
	}
	f.Page, f.PerPage = domain.NormalizePage(f.Page, f.PerPage)
	items, total, err := s.orders.List(ctx, f)
	if err != nil {
		return nil, domain.ListMeta{}, err
	}
	return items, domain.ListMeta{
		Page:       f.Page,
		PerPage:    f.PerPage,
		Total:      total,
		TotalPages: domain.TotalPages(total, f.PerPage),
	}, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, id uuid.UUID, actorID uuid.UUID, role string, in UpdateStatusInput) (domain.Order, error) {
	if err := validate.Struct(in); err != nil {
		return domain.Order{}, err
	}

	var updated domain.Order
	err := s.store.WithTx(ctx, func(tx pgx.Tx) error {
		orders := s.orders.WithDB(tx)
		products := s.products.WithDB(tx)

		order, err := orders.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if role != domain.RoleAdmin {
			if order.CreatedBy == nil || *order.CreatedBy != actorID {
				return domain.ErrForbidden
			}
			if in.Status != domain.OrderStatusCancelled {
				return domain.ErrForbidden
			}
		}
		if order.Status == in.Status {
			updated = order
			return nil
		}
		if !domain.CanTransition(order.Status, in.Status) {
			return fmt.Errorf("%s -> %s: %w", order.Status, in.Status, domain.ErrInvalidTransition)
		}
		if in.Status == domain.OrderStatusCancelled {
			for _, item := range order.Items {
				if err := products.AdjustStock(ctx, item.ProductID, item.Quantity); err != nil {
					return err
				}
			}
		}
		updated, err = orders.UpdateStatus(ctx, id, in.Status)
		return err
	})
	return updated, err
}
