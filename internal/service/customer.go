package service

import (
	"context"
	"strings"

	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/validate"
	"github.com/google/uuid"
)

type CustomerStore interface {
	Create(ctx context.Context, c domain.Customer) (domain.Customer, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Customer, error)
	Update(ctx context.Context, c domain.Customer) (domain.Customer, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, f domain.CustomerFilter) ([]domain.Customer, int, error)
}

type CustomerService struct {
	store CustomerStore
}

func NewCustomerService(store CustomerStore) *CustomerService {
	return &CustomerService{store: store}
}

type CustomerInput struct {
	Name  string `json:"name" validate:"required,min=2,max=120"`
	Email string `json:"email" validate:"required,email,max=255"`
	Phone string `json:"phone" validate:"omitempty,max=32"`
}

func (s *CustomerService) Create(ctx context.Context, in CustomerInput) (domain.Customer, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	if err := validate.Struct(in); err != nil {
		return domain.Customer{}, err
	}
	return s.store.Create(ctx, domain.Customer{
		ID:    uuid.New(),
		Name:  in.Name,
		Email: in.Email,
		Phone: strings.TrimSpace(in.Phone),
	})
}

func (s *CustomerService) Get(ctx context.Context, id uuid.UUID) (domain.Customer, error) {
	return s.store.GetByID(ctx, id)
}

func (s *CustomerService) Update(ctx context.Context, id uuid.UUID, in CustomerInput) (domain.Customer, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	if err := validate.Struct(in); err != nil {
		return domain.Customer{}, err
	}
	return s.store.Update(ctx, domain.Customer{
		ID:    id,
		Name:  in.Name,
		Email: in.Email,
		Phone: strings.TrimSpace(in.Phone),
	})
}

func (s *CustomerService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func (s *CustomerService) List(ctx context.Context, f domain.CustomerFilter) ([]domain.Customer, domain.ListMeta, error) {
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
