package usecase_test

import (
	"context"
	"sync"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/liliksetyawan/kasir/internal/adapter/discount"
	"github.com/liliksetyawan/kasir/internal/adapter/tax"
	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/app/usecase"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// --- fakes ---

type fakeProductRepo struct {
	mu       sync.Mutex
	byID     map[string]*domain.Product
	declines int // simulate stock conflict for N calls
}

func newFakeProductRepo(p ...*domain.Product) *fakeProductRepo {
	r := &fakeProductRepo{byID: map[string]*domain.Product{}}
	for _, x := range p {
		r.byID[x.ID] = x
	}
	return r
}

func (r *fakeProductRepo) Get(_ context.Context, id string) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.byID[id]
	if !ok {
		return nil, port.ErrNotFound
	}
	cp := *p
	return &cp, nil
}
func (r *fakeProductRepo) GetBySKU(_ context.Context, _ string) (*domain.Product, error) { return nil, port.ErrNotFound }
func (r *fakeProductRepo) List(_ context.Context) ([]*domain.Product, error)             { return nil, nil }
func (r *fakeProductRepo) Create(_ context.Context, _ *domain.Product) error             { return nil }
func (r *fakeProductRepo) Update(_ context.Context, _ *domain.Product) error             { return nil }
func (r *fakeProductRepo) DecrementStock(_ context.Context, id string, qty, version int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.declines > 0 {
		r.declines--
		return port.ErrStockConflict
	}
	p, ok := r.byID[id]
	if !ok {
		return port.ErrNotFound
	}
	if p.Version != version {
		return port.ErrStockConflict
	}
	if p.Stock < qty {
		return domain.ErrInsufficientStock
	}
	p.Stock -= qty
	p.Version++
	return nil
}

type fakeSaleRepo struct {
	saved []*domain.Sale
}

func (r *fakeSaleRepo) Save(_ context.Context, s *domain.Sale) error {
	r.saved = append(r.saved, s)
	return nil
}
func (r *fakeSaleRepo) Get(_ context.Context, id string) (*domain.Sale, error) {
	for _, s := range r.saved {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, port.ErrNotFound
}
func (r *fakeSaleRepo) List(_ context.Context, _ string) ([]*domain.Sale, error) {
	return r.saved, nil
}
func (r *fakeSaleRepo) SetStatus(_ context.Context, id string, status domain.SaleStatus) error {
	for _, s := range r.saved {
		if s.ID == id {
			s.Status = status
			return nil
		}
	}
	return port.ErrNotFound
}
func (r *fakeSaleRepo) CashTotals(_ context.Context, _ string) (decimal.Decimal, decimal.Decimal, error) {
	return decimal.Zero, decimal.Zero, nil
}

type fakeSessions struct{}

func (fakeSessions) Save(_ context.Context, _ *domain.CashSession) error { return nil }
func (fakeSessions) Get(_ context.Context, _ string) (*domain.CashSession, error) {
	return nil, port.ErrNotFound
}
func (fakeSessions) OpenByTerminal(_ context.Context, _ string) (*domain.CashSession, error) {
	return nil, port.ErrNotFound
}

type fakeIdem struct {
	m map[string]string
}

func newFakeIdem() *fakeIdem                                                { return &fakeIdem{m: map[string]string{}} }
func (f *fakeIdem) Lookup(_ context.Context, k string) (string, error)     { return f.m[k], nil }
func (f *fakeIdem) Save(_ context.Context, k, sid string) error            { f.m[k] = sid; return nil }

func setup() (*usecase.SaleUseCase, *fakeProductRepo, *fakeSaleRepo, *fakeIdem) {
	products := newFakeProductRepo(
		&domain.Product{ID: "p1", SKU: "S1", Name: "Es Teh", UnitPrice: decimal.NewFromInt(5000), Stock: 10, Version: 1},
		&domain.Product{ID: "p2", SKU: "S2", Name: "Nasi Goreng", UnitPrice: decimal.NewFromInt(25000), Stock: 5, Version: 1},
	)
	sales := &fakeSaleRepo{}
	idem := newFakeIdem()
	uc := &usecase.SaleUseCase{
		Sales:       sales,
		Products:    products,
		Sessions:    fakeSessions{},
		Idempotency: idem,
		Tax:         tax.NewFlat(11, "PPN"),
		Discounts:   discount.NewEngine(),
	}
	return uc, products, sales, idem
}

func TestCreateSale_TaxAppliedOnPostDiscountTotal(t *testing.T) {
	uc, _, _, _ := setup()
	uc.Discounts = discount.NewEngine(discount.NewFlat(10000, "Rp10k off"))

	sale, err := uc.CreateSale(context.Background(), usecase.NewSaleRequest{
		TerminalID: "T-01", CashierID: "u-1",
		Lines:    []usecase.NewSaleLine{{ProductID: "p2", Qty: 1}}, // 25000
		Payments: []usecase.NewSalePayment{{Method: domain.PaymentCash, Amount: decimal.NewFromInt(30000)}},
	})
	require.NoError(t, err)
	// 25000 - 10000 discount = 15000; tax 11% = 1650; total = 16650.
	assert.Equal(t, "25000", sale.Subtotal.String())
	assert.Equal(t, "10000", sale.Discount.String())
	assert.Equal(t, "1650", sale.Tax.String())
	assert.Equal(t, "16650", sale.Total.String())
	assert.Equal(t, domain.StatusCompleted, sale.Status)
}

func TestCreateSale_RejectsInsufficientStock(t *testing.T) {
	uc, _, _, _ := setup()
	_, err := uc.CreateSale(context.Background(), usecase.NewSaleRequest{
		TerminalID: "T-01", CashierID: "u-1",
		Lines:    []usecase.NewSaleLine{{ProductID: "p2", Qty: 999}},
		Payments: []usecase.NewSalePayment{{Method: domain.PaymentCash, Amount: decimal.NewFromInt(1)}},
	})
	assert.ErrorIs(t, err, domain.ErrInsufficientStock)
}

func TestCreateSale_Idempotency(t *testing.T) {
	uc, _, sales, _ := setup()
	req := usecase.NewSaleRequest{
		TerminalID: "T-01", CashierID: "u-1",
		Lines:          []usecase.NewSaleLine{{ProductID: "p1", Qty: 2}},
		Payments:       []usecase.NewSalePayment{{Method: domain.PaymentCash, Amount: decimal.NewFromInt(20000)}},
		IdempotencyKey: "abc-123",
	}
	first, err := uc.CreateSale(context.Background(), req)
	require.NoError(t, err)
	second, err := uc.CreateSale(context.Background(), req)
	require.NoError(t, err)

	assert.Equal(t, first.ID, second.ID, "duplicate POST returns same sale")
	assert.Len(t, sales.saved, 1, "only one sale persisted")
}

func TestRefundSale_CreatesNegativeMirror(t *testing.T) {
	uc, _, _, _ := setup()
	orig, err := uc.CreateSale(context.Background(), usecase.NewSaleRequest{
		TerminalID: "T-01", CashierID: "u-1",
		Lines:    []usecase.NewSaleLine{{ProductID: "p1", Qty: 2}},
		Payments: []usecase.NewSalePayment{{Method: domain.PaymentCash, Amount: decimal.NewFromInt(20000)}},
	})
	require.NoError(t, err)

	refund, err := uc.RefundSale(context.Background(), orig.ID, "u-manager")
	require.NoError(t, err)
	assert.Equal(t, orig.ID, refund.OriginalSaleID)
	assert.True(t, refund.Total.IsNegative(), "refund total is negative")
	assert.Len(t, refund.Lines, len(orig.Lines))

	// Original is now marked REFUNDED.
	fetched, _ := uc.Get(context.Background(), orig.ID)
	assert.Equal(t, domain.StatusRefunded, fetched.Status)
}
