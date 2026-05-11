package discount_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/liliksetyawan/kasir/internal/adapter/discount"
)

func cart(subtotal int64, lines ...discount.CartLine) *discount.Cart {
	return &discount.Cart{Subtotal: decimal.NewFromInt(subtotal), Lines: lines}
}

func line(sku string, qty int, unit int64) discount.CartLine {
	return discount.CartLine{SKU: sku, Qty: qty, UnitPrice: decimal.NewFromInt(unit)}
}

func TestPercentage(t *testing.T) {
	r := discount.NewPercentage(10, "10% off")
	got, _ := r.Apply(cart(100000))
	assert.Equal(t, "10000", got.String())
}

func TestFlat_CappedToSubtotal(t *testing.T) {
	r := discount.NewFlat(150000, "Big flat")
	got, _ := r.Apply(cart(100000))
	// Cap at subtotal — total cannot go negative.
	assert.Equal(t, "100000", got.String())
}

// BOGO: buy 2 get 1 free. Cart of 5 → groups of 3 = 1 group → 1 unit free.
func TestBOGO_Groups(t *testing.T) {
	r := discount.NewBOGO("SKU1", 2, 1, "BOGO")
	got, _ := r.Apply(cart(50000, line("SKU1", 5, 10000)))
	assert.Equal(t, "10000", got.String())
}

func TestMinSpendBonus_Triggered(t *testing.T) {
	r := discount.NewMinSpendBonus(50000, 5000, "Spend Rp50k")
	got, _ := r.Apply(cart(60000))
	assert.Equal(t, "5000", got.String())
}

func TestMinSpendBonus_NotTriggered(t *testing.T) {
	r := discount.NewMinSpendBonus(50000, 5000, "Spend Rp50k")
	got, _ := r.Apply(cart(40000))
	assert.True(t, got.IsZero())
}

func TestApplyAll_CapsAtSubtotal(t *testing.T) {
	rules := []discount.Rule{
		discount.NewFlat(60000, "first"),
		discount.NewFlat(60000, "second"),
	}
	got, _ := discount.ApplyAll(cart(100000), rules)
	// Two 60k discounts on a 100k cart must cap at 100k.
	assert.Equal(t, "100000", got.String())
}
