package service

import (
	"context"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/validate"
	"github.com/google/uuid"
)

type ProductStore interface {
	Create(ctx context.Context, p domain.Product) (domain.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error)
	Update(ctx context.Context, p domain.Product) (domain.Product, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error)
}

type ProductService struct {
	store ProductStore
}

func NewProductService(store ProductStore) *ProductService {
	return &ProductService{store: store}
}

type ProductInput struct {
	SKU         string `json:"sku" validate:"required,min=2,max=64"`
	Name        string `json:"name" validate:"required,min=2,max=160"`
	Description string `json:"description" validate:"max=2000"`
	PriceCents  int64  `json:"price_cents" validate:"gte=0"`
	Stock       int    `json:"stock" validate:"gte=0"`
}

func (s *ProductService) Create(ctx context.Context, in ProductInput) (domain.Product, error) {
	normalizeProduct(&in)
	if err := validate.Struct(in); err != nil {
		return domain.Product{}, err
	}
	return s.store.Create(ctx, domain.Product{
		ID:          uuid.New(),
		SKU:         in.SKU,
		Name:        in.Name,
		Description: in.Description,
		PriceCents:  in.PriceCents,
		Stock:       in.Stock,
	})
}

func (s *ProductService) Get(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	return s.store.GetByID(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, id uuid.UUID, in ProductInput) (domain.Product, error) {
	normalizeProduct(&in)
	if err := validate.Struct(in); err != nil {
		return domain.Product{}, err
	}
	return s.store.Update(ctx, domain.Product{
		ID:          id,
		SKU:         in.SKU,
		Name:        in.Name,
		Description: in.Description,
		PriceCents:  in.PriceCents,
		Stock:       in.Stock,
	})
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func (s *ProductService) List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, domain.ListMeta, error) {
	f.Page, f.PerPage = domain.NormalizePage(f.Page, f.PerPage)
	items, total, err := s.store.List(ctx, f)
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

func normalizeProduct(in *ProductInput) {
	in.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
}
