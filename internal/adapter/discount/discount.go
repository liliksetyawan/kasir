// Package discount implements pluggable discount rules. Apply order
// (decided by the use case, not the rules themselves):
//
//  1. line discounts — applied to a specific SaleLine before tax
//  2. cart discounts — applied to the post-line subtotal
//  3. coupon code — single coupon, applied last
//
// Tax is computed *after* discounts, so customers pay tax on the
// post-discount total (Indonesian retail convention).
package discount

import (
	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/domain"
)

// Rule is the contract. Implementations stateless; pure functions over
// the cart snapshot.
type Rule interface {
	Apply(cart *Cart) (reduction decimal.Decimal, label string)
}

// Cart is the read-only view of an in-progress sale a discount rule sees.
// We pass a struct instead of *domain.Sale so the discount package
// doesn't import the whole domain (cleaner DI).
type Cart struct {
	Lines    []CartLine
	Subtotal decimal.Decimal
}

type CartLine struct {
	ProductID string
	SKU       string
	Qty       int
	UnitPrice decimal.Decimal
	LineTotal decimal.Decimal
}

// FromSale converts a *domain.Sale into a discount.Cart snapshot.
func FromSale(s *domain.Sale) *Cart {
	c := &Cart{Subtotal: s.Subtotal}
	for _, l := range s.Lines {
		c.Lines = append(c.Lines, CartLine{
			ProductID: l.ProductID,
			SKU:       l.SKU,
			Qty:       l.Qty,
			UnitPrice: l.UnitPrice,
			LineTotal: l.LineTotal,
		})
	}
	return c
}

// Percentage takes a flat percent off the subtotal.
type Percentage struct {
	Percent decimal.Decimal // 0..100
	Name    string
}

func NewPercentage(percent float64, name string) *Percentage {
	return &Percentage{Percent: decimal.NewFromFloat(percent), Name: name}
}

func (r *Percentage) Apply(cart *Cart) (decimal.Decimal, string) {
	return cart.Subtotal.Mul(r.Percent).Div(decimal.NewFromInt(100)), r.Name
}

// Flat takes a fixed amount off the subtotal. Capped to subtotal so the
// total never goes negative.
type Flat struct {
	Amount decimal.Decimal
	Name   string
}

func NewFlat(amount float64, name string) *Flat {
	return &Flat{Amount: decimal.NewFromFloat(amount), Name: name}
}

func (r *Flat) Apply(cart *Cart) (decimal.Decimal, string) {
	if r.Amount.GreaterThan(cart.Subtotal) {
		return cart.Subtotal, r.Name
	}
	return r.Amount, r.Name
}

// BOGO ("buy one get one") — for every N units of SKU on the cart, the
// (N+1)th-Mth is free. Rounds down — buying 2 with N=2 gives 1 free,
// buying 5 with N=2 gives 2 free.
type BOGO struct {
	SKU        string
	BuyQty     int // buy this many to trigger
	FreeQty    int // get this many free
	Name       string
}

func NewBOGO(sku string, buy, free int, name string) *BOGO {
	return &BOGO{SKU: sku, BuyQty: buy, FreeQty: free, Name: name}
}

func (r *BOGO) Apply(cart *Cart) (decimal.Decimal, string) {
	for _, l := range cart.Lines {
		if l.SKU != r.SKU {
			continue
		}
		// Number of "buy" groups in the cart × free units per group.
		groups := l.Qty / (r.BuyQty + r.FreeQty)
		freeUnits := groups * r.FreeQty
		if freeUnits <= 0 {
			return decimal.Zero, r.Name
		}
		return l.UnitPrice.Mul(decimal.NewFromInt(int64(freeUnits))), r.Name
	}
	return decimal.Zero, r.Name
}

// MinSpendBonus triggers a flat reduction once the cart subtotal hits
// MinSpend. Useful for "spend Rp 50k, get Rp 5k off" promos.
type MinSpendBonus struct {
	MinSpend decimal.Decimal
	Bonus    decimal.Decimal
	Name     string
}

func NewMinSpendBonus(minSpend, bonus float64, name string) *MinSpendBonus {
	return &MinSpendBonus{
		MinSpend: decimal.NewFromFloat(minSpend),
		Bonus:    decimal.NewFromFloat(bonus),
		Name:     name,
	}
}

func (r *MinSpendBonus) Apply(cart *Cart) (decimal.Decimal, string) {
	if cart.Subtotal.LessThan(r.MinSpend) {
		return decimal.Zero, r.Name
	}
	return r.Bonus, r.Name
}

// Coupon wraps another rule, only activating it when the user enters
// the matching code. The wrapping pattern means coupon codes can
// activate *any* of the other rule types — flexible without special-
// casing on the cashier UI side.
type Coupon struct {
	Code  string
	Inner Rule
	Name  string
}

func NewCoupon(code string, inner Rule, name string) *Coupon {
	return &Coupon{Code: code, Inner: inner, Name: name}
}

func (r *Coupon) Apply(cart *Cart) (decimal.Decimal, string) {
	return r.Inner.Apply(cart)
}

// ApplyAll runs a slice of rules against the cart and returns the sum
// of reductions plus an audit trail of (label, amount) pairs.
type Applied struct {
	Label  string
	Amount decimal.Decimal
}

func ApplyAll(cart *Cart, rules []Rule) (total decimal.Decimal, applied []Applied) {
	total = decimal.Zero
	for _, rule := range rules {
		amt, label := rule.Apply(cart)
		if amt.IsZero() {
			continue
		}
		total = total.Add(amt)
		applied = append(applied, Applied{Label: label, Amount: amt})
	}
	// Never let total discount exceed subtotal.
	if total.GreaterThan(cart.Subtotal) {
		total = cart.Subtotal
	}
	return total, applied
}
