// Package usecase orchestrates the business flows. Each use case is a
// thin coordinator: load aggregates, mutate via domain methods, persist.
// No SQL, no HTTP, no JSON — those live in adapters.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/adapter/discount"
	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// SaleUseCase covers the sale lifecycle: create, complete (pay), refund,
// list, get. Tax + discount engines plug in by interface so unit tests
// can use fakes.
type SaleUseCase struct {
	Sales       port.SaleRepo
	Products    port.ProductRepo
	Sessions    port.CashSessionRepo
	Idempotency port.IdempotencyRepo
	Tax         port.TaxEngine
	Discounts   port.DiscountEngine

	// Publisher is optional — set in main when WS is wired. nil-safe.
	Publisher SalePublisher
}

// SalePublisher fans out sale events to live clients (WS). Optional.
type SalePublisher interface {
	PublishSaleCompleted(ctx context.Context, s *domain.Sale)
}

// NewSaleRequest is the input to CreateSale.
type NewSaleRequest struct {
	TerminalID    string
	CashierID     string
	CashSessionID string
	Lines         []NewSaleLine
	Payments      []NewSalePayment
	// IdempotencyKey: if non-empty, a duplicate POST with the same key
	// returns the originally created sale instead of double-creating.
	IdempotencyKey string
}

type NewSaleLine struct {
	ProductID string
	Qty       int
}

type NewSalePayment struct {
	Method    domain.PaymentMethod
	Amount    decimal.Decimal
	Reference string
}

// CreateSale is the cashier flow: build a sale from products in the
// catalog, apply tax + discounts, take payments, complete the sale,
// deduct stock.
//
// All-or-nothing in spirit; the actual atomicity here is per-step (no
// distributed tx in this demo). Stock decrement uses optimistic
// concurrency so two terminals racing on the last unit can't oversell.
func (u *SaleUseCase) CreateSale(ctx context.Context, req NewSaleRequest) (*domain.Sale, error) {
	// 1) Idempotency short-circuit.
	if req.IdempotencyKey != "" {
		if existingID, err := u.Idempotency.Lookup(ctx, req.IdempotencyKey); err == nil && existingID != "" {
			return u.Sales.Get(ctx, existingID)
		}
	}

	if len(req.Lines) == 0 {
		return nil, domain.ErrEmptyCart
	}

	// 2) Materialize lines from products. Prices snapshotted here.
	sale := &domain.Sale{
		ID:            uuid.NewString(),
		TerminalID:    req.TerminalID,
		CashierID:     req.CashierID,
		CashSessionID: req.CashSessionID,
		Status:        domain.StatusOpen,
		CreatedAt:     time.Now().UTC(),
	}

	type stockChange struct {
		productID string
		qty       int
		version   int
	}
	var changes []stockChange

	for _, l := range req.Lines {
		p, err := u.Products.Get(ctx, l.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %s: %w", l.ProductID, err)
		}
		if l.Qty <= 0 {
			return nil, domain.ErrInvalidQty
		}
		if p.Stock < l.Qty {
			return nil, domain.ErrInsufficientStock
		}
		line := domain.SaleLine{
			ID:        uuid.NewString(),
			SaleID:    sale.ID,
			ProductID: p.ID,
			SKU:       p.SKU,
			Name:      p.Name,
			Qty:       l.Qty,
			UnitPrice: p.UnitPrice,
		}
		if err := sale.AddLine(line); err != nil {
			return nil, err
		}
		changes = append(changes, stockChange{productID: p.ID, qty: l.Qty, version: p.Version})
	}

	// 3) Apply discounts (mutates sale.Discount via recompute path).
	cart := discount.FromSale(sale)
	discTotal, _ := u.Discounts.Apply(cart)
	sale.Discount = discTotal

	// 4) Apply tax on (subtotal - discount).
	base := sale.Subtotal.Sub(discTotal)
	if base.IsNegative() {
		base = decimal.Zero
	}
	taxAmt, _ := u.Tax.Apply(base)
	sale.Tax = taxAmt
	sale.Total = base.Add(taxAmt)

	// 5) Record payments.
	for _, p := range req.Payments {
		if err := sale.AddPayment(domain.Payment{
			ID:        uuid.NewString(),
			SaleID:    sale.ID,
			Method:    p.Method,
			Amount:    p.Amount,
			Reference: p.Reference,
			CreatedAt: time.Now().UTC(),
		}); err != nil {
			return nil, err
		}
	}

	// 6) Complete (checks payments cover total, sets CompletedAt).
	if err := sale.Complete(); err != nil {
		return nil, err
	}

	// 7) Deduct stock with optimistic concurrency. Bail on first
	// conflict — caller gets to retry the whole POST.
	for _, c := range changes {
		if err := u.Products.DecrementStock(ctx, c.productID, c.qty, c.version); err != nil {
			return nil, fmt.Errorf("decrement %s: %w", c.productID, err)
		}
	}

	// 8) Persist sale + idempotency mapping.
	if err := u.Sales.Save(ctx, sale); err != nil {
		return nil, err
	}
	if req.IdempotencyKey != "" {
		_ = u.Idempotency.Save(ctx, req.IdempotencyKey, sale.ID)
	}

	if u.Publisher != nil {
		u.Publisher.PublishSaleCompleted(ctx, sale)
	}
	return sale, nil
}

// Get returns a sale by ID.
func (u *SaleUseCase) Get(ctx context.Context, id string) (*domain.Sale, error) {
	return u.Sales.Get(ctx, id)
}

// List returns sales for a session (defaults to all if sessionID == "").
func (u *SaleUseCase) List(ctx context.Context, sessionID string) ([]*domain.Sale, error) {
	return u.Sales.List(ctx, sessionID)
}

// RefundSale creates a new sale row with negative monetary fields and
// a back-reference to the original via OriginalSaleID. Original is
// marked REFUNDED for the audit trail. Stock is *not* added back —
// real shops decide separately whether to restock or write off.
func (u *SaleUseCase) RefundSale(ctx context.Context, originalID, cashierID string) (*domain.Sale, error) {
	orig, err := u.Sales.Get(ctx, originalID)
	if err != nil {
		return nil, err
	}
	if orig.Status != domain.StatusCompleted {
		return nil, domain.ErrCannotRefundOpenSale
	}

	now := time.Now().UTC()
	refund := &domain.Sale{
		ID:             uuid.NewString(),
		TerminalID:     orig.TerminalID,
		CashierID:      cashierID,
		CashSessionID:  orig.CashSessionID,
		OriginalSaleID: orig.ID,
		Status:         domain.StatusCompleted,
		Subtotal:       orig.Subtotal.Neg(),
		Discount:       orig.Discount.Neg(),
		Tax:            orig.Tax.Neg(),
		Total:          orig.Total.Neg(),
		Paid:           orig.Paid.Neg(),
		Change:         decimal.Zero,
		CreatedAt:      now,
		CompletedAt:    &now,
	}
	for _, l := range orig.Lines {
		refund.Lines = append(refund.Lines, domain.SaleLine{
			ID:        uuid.NewString(),
			SaleID:    refund.ID,
			ProductID: l.ProductID,
			SKU:       l.SKU,
			Name:      l.Name,
			Qty:       -l.Qty,
			UnitPrice: l.UnitPrice,
			Discount:  l.Discount.Neg(),
			Tax:       l.Tax.Neg(),
			LineTotal: l.LineTotal.Neg(),
		})
	}
	// Mirror tenders so the cash session reconciles correctly: a cash
	// refund pulls cash out of the drawer.
	for _, p := range orig.Payments {
		refund.Payments = append(refund.Payments, domain.Payment{
			ID:        uuid.NewString(),
			SaleID:    refund.ID,
			Method:    p.Method,
			Amount:    p.Amount.Neg(),
			Reference: p.Reference,
			CreatedAt: now,
		})
	}

	if err := u.Sales.Save(ctx, refund); err != nil {
		return nil, err
	}
	if err := u.Sales.SetStatus(ctx, orig.ID, domain.StatusRefunded); err != nil {
		return nil, err
	}

	if u.Publisher != nil {
		u.Publisher.PublishSaleCompleted(ctx, refund)
	}
	return refund, nil
}

// ErrSessionMismatch is returned when a sale references a closed session.
var ErrSessionMismatch = errors.New("usecase: cash session not open or mismatched")
