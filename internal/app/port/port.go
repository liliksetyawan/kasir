// Package port declares the interfaces use cases depend on. Adapters
// (postgres, http, ws) live elsewhere and *implement* these. Domain
// never imports port; port never imports adapter — hexagonal flow.
package port

import (
	"context"

	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/adapter/discount"
	"github.com/liliksetyawan/kasir/internal/adapter/tax"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// ProductRepo persists and queries products. The version field is the
// optimistic-concurrency token used during stock decrement.
type ProductRepo interface {
	Get(ctx context.Context, id string) (*domain.Product, error)
	GetBySKU(ctx context.Context, sku string) (*domain.Product, error)
	List(ctx context.Context) ([]*domain.Product, error)
	Create(ctx context.Context, p *domain.Product) error
	Update(ctx context.Context, p *domain.Product) error
	// DecrementStock atomically subtracts qty if version matches.
	// Returns ErrStockConflict when version drifted (caller retries).
	DecrementStock(ctx context.Context, id string, qty, version int) error
}

// SaleRepo persists sales (header + lines + payments together).
type SaleRepo interface {
	Save(ctx context.Context, s *domain.Sale) error
	Get(ctx context.Context, id string) (*domain.Sale, error)
	List(ctx context.Context, sessionID string) ([]*domain.Sale, error)
	// SetStatus updates only the status column (used by RefundSale on
	// the original sale).
	SetStatus(ctx context.Context, id string, status domain.SaleStatus) error
	// CashTotals returns sum(cash payments) and sum(cash refunds) for a
	// closed session. Used to compute expected cash.
	CashTotals(ctx context.Context, sessionID string) (in, out decimal.Decimal, err error)
}

// CashSessionRepo persists cash sessions.
type CashSessionRepo interface {
	Save(ctx context.Context, c *domain.CashSession) error
	Get(ctx context.Context, id string) (*domain.CashSession, error)
	OpenByTerminal(ctx context.Context, terminalID string) (*domain.CashSession, error)
}

// IdempotencyRepo backs the Idempotency-Key middleware.
type IdempotencyRepo interface {
	// Lookup returns the saved sale_id for a key, or ("", nil) if unseen.
	Lookup(ctx context.Context, key string) (string, error)
	// Save records (key → saleID); idempotent on the key (existing rows
	// silently ignored).
	Save(ctx context.Context, key, saleID string) error
}

// TaxEngine is the use case's view of the tax adapter. Boundary lives
// here so use cases stay free of adapter imports at the contract layer.
type TaxEngine interface {
	Apply(subtotal decimal.Decimal) (tax decimal.Decimal, label string)
}

// DiscountEngine bundles the rules the cart goes through. Implementations
// can be a simple slice wrapper or a DB-backed loader.
type DiscountEngine interface {
	Apply(cart *discount.Cart) (total decimal.Decimal, applied []discount.Applied)
}

// Compile-time assertion that the adapter rule types satisfy the
// engine ports — keeps imports honest if someone renames an Apply.
var (
	_ TaxEngine = (tax.Rule)(nil)
)
