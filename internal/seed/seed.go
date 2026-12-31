package seed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RealGrinch/go-orders-api/internal/auth"
	"github.com/RealGrinch/go-orders-api/internal/domain"
	"github.com/RealGrinch/go-orders-api/internal/repository"
	"github.com/google/uuid"
)

const (
	DemoAdminEmail    = "admin@example.com"
	DemoAdminPassword = "DemoAdmin123!"
	DemoUserEmail     = "user@example.com"
	DemoUserPassword  = "DemoUser123!"
)

// Run inserts fictional demo records if the users table is empty.
func Run(ctx context.Context, store *repository.Store, log *slog.Logger) error {
	users := repository.NewUserRepository(store.Pool())
	n, err := users.Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		log.Info("seed skipped; users already present")
		return nil
	}

	adminHash, err := auth.HashPassword(DemoAdminPassword)
	if err != nil {
		return err
	}
	userHash, err := auth.HashPassword(DemoUserPassword)
	if err != nil {
		return err
	}

	admin, err := users.Create(ctx, domain.User{
		ID: uuid.New(), Email: DemoAdminEmail, PasswordHash: adminHash, Role: domain.RoleAdmin,
	})
	if err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	demoUser, err := users.Create(ctx, domain.User{
		ID: uuid.New(), Email: DemoUserEmail, PasswordHash: userHash, Role: domain.RoleUser,
	})
	if err != nil {
		return fmt.Errorf("seed user: %w", err)
	}

	customers := repository.NewCustomerRepository(store.Pool())
	mira, err := customers.Create(ctx, domain.Customer{ID: uuid.New(), Name: "Mira Solenne", Email: "mira.solenne@example.com", Phone: "+1-202-555-0148"})
	if err != nil {
		return err
	}
	kenji, err := customers.Create(ctx, domain.Customer{ID: uuid.New(), Name: "Kenji Aoyama", Email: "kenji.aoyama@example.com", Phone: "+81-3-5555-0199"})
	if err != nil {
		return err
	}
	if _, err := customers.Create(ctx, domain.Customer{ID: uuid.New(), Name: "Lila Okonkwo", Email: "lila.okonkwo@example.com", Phone: "+234-1-555-0173"}); err != nil {
		return err
	}

	products := repository.NewProductRepository(store.Pool())
	lamp, err := products.Create(ctx, domain.Product{ID: uuid.New(), SKU: "ADL-100", Name: "Aurora Desk Lamp", Description: "Fictional warm LED desk lamp for the demo catalog.", PriceCents: 4590, Stock: 24})
	if err != nil {
		return err
	}
	keyboard, err := products.Create(ctx, domain.Product{ID: uuid.New(), SKU: "NMK-75", Name: "Nimbus Mechanical Keyboard", Description: "Fictional 75% keyboard used only in this demo.", PriceCents: 12900, Stock: 12})
	if err != nil {
		return err
	}
	mug, err := products.Create(ctx, domain.Product{ID: uuid.New(), SKU: "HCM-12", Name: "Harbor Ceramic Mug", Description: "Fictional 350 ml mug.", PriceCents: 1800, Stock: 40})
	if err != nil {
		return err
	}
	if _, err := products.Create(ctx, domain.Product{ID: uuid.New(), SKU: "PCK-01", Name: "Paper Crane Kit", Description: "Fictional stationery kit, currently out of stock.", PriceCents: 950, Stock: 0}); err != nil {
		return err
	}

	orders := repository.NewOrderRepository(store.Pool())
	if err := products.AdjustStock(ctx, lamp.ID, -1); err != nil {
		return err
	}
	if err := products.AdjustStock(ctx, mug.ID, -2); err != nil {
		return err
	}
	if _, err := orders.Create(ctx, domain.Order{
		ID: uuid.New(), CustomerID: mira.ID, CreatedBy: &demoUser.ID, Status: domain.OrderStatusPending,
		TotalCents: lamp.PriceCents + mug.PriceCents*2, Notes: "Demo order for README examples.",
		Items: []domain.OrderItem{
			{ID: uuid.New(), ProductID: lamp.ID, Quantity: 1, UnitPriceCents: lamp.PriceCents},
			{ID: uuid.New(), ProductID: mug.ID, Quantity: 2, UnitPriceCents: mug.PriceCents},
		},
	}); err != nil {
		return err
	}

	if err := products.AdjustStock(ctx, keyboard.ID, -1); err != nil {
		return err
	}
	if _, err := orders.Create(ctx, domain.Order{
		ID: uuid.New(), CustomerID: kenji.ID, CreatedBy: &admin.ID, Status: domain.OrderStatusConfirmed,
		TotalCents: keyboard.PriceCents, Notes: "Fictional confirmed order.",
		Items: []domain.OrderItem{
			{ID: uuid.New(), ProductID: keyboard.ID, Quantity: 1, UnitPriceCents: keyboard.PriceCents},
		},
	}); err != nil {
		return err
	}

	log.Info("demo seed data inserted",
		"admin_email", DemoAdminEmail,
		"user_email", DemoUserEmail,
	)
	return nil
}
