package tax_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/liliksetyawan/kasir/internal/adapter/tax"
)

func TestFlatTax(t *testing.T) {
	r := tax.NewFlat(11, "PPN")
	got, label := r.Apply(decimal.NewFromInt(100000))
	assert.Equal(t, "11000", got.String())
	assert.Equal(t, "PPN", label)
}

func TestBracketedTax(t *testing.T) {
	r := tax.NewBracketed("Luxury", []tax.Bracket{
		{UpTo: decimal.NewFromInt(100000), Percent: decimal.NewFromInt(11)},
		{UpTo: decimal.Zero, Percent: decimal.NewFromInt(20)}, // terminal
	})

	t.Run("low bracket", func(t *testing.T) {
		got, _ := r.Apply(decimal.NewFromInt(50000))
		assert.Equal(t, "5500", got.String())
	})
	t.Run("high bracket", func(t *testing.T) {
		got, _ := r.Apply(decimal.NewFromInt(500000))
		assert.Equal(t, "100000", got.String())
	})
}

// Compound: 5% service charge, then 11% PPN on (subtotal + service).
// Subtotal 100000:
//   service = 5000
//   ppn = 105000 * 0.11 = 11550
//   total = 16550
func TestCompoundTax(t *testing.T) {
	r := tax.NewCompound("Service+PPN",
		tax.NewFlat(5, "Service"),
		tax.NewFlat(11, "PPN"),
	)
	got, _ := r.Apply(decimal.NewFromInt(100000))
	assert.Equal(t, "16550", got.String())
}

func TestZeroTax(t *testing.T) {
	got, _ := tax.NewZero("Exempt").Apply(decimal.NewFromInt(100000))
	assert.True(t, got.IsZero())
}
