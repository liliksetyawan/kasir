// Package tax implements pluggable tax rules. The TaxRule interface is
// trivial — given a subtotal, return tax amount + a label — so adding a
// new rule type is just a new struct + Apply method. Rules can be
// composed (CompoundRule) so e.g. "5% service charge then 11% PPN on
// subtotal+service" works without special-case code.
package tax

import (
	"github.com/shopspring/decimal"
)

// Rule is the contract. Implementations stateless once constructed.
type Rule interface {
	Apply(subtotal decimal.Decimal) (tax decimal.Decimal, label string)
}

// Flat applies a single percentage to the subtotal — the most common
// case (PPN 11% in Indonesia).
type Flat struct {
	Percent decimal.Decimal // e.g. 11 for 11%
	Name    string
}

func NewFlat(percent float64, name string) *Flat {
	return &Flat{Percent: decimal.NewFromFloat(percent), Name: name}
}

func (r *Flat) Apply(subtotal decimal.Decimal) (decimal.Decimal, string) {
	tax := subtotal.Mul(r.Percent).Div(decimal.NewFromInt(100))
	return tax, r.Name
}

// Bracket is one row in a progressive tax table.
//
// UpTo is exclusive — the bracket applies to subtotals strictly less
// than UpTo. A zero UpTo means "no upper bound" (terminal bracket).
type Bracket struct {
	UpTo    decimal.Decimal
	Percent decimal.Decimal
}

// Bracketed implements progressive taxation: the rate applied depends
// on which bracket the subtotal falls into. Useful for luxury / sin tax
// schemes ("Rp 0-100k at 11%, Rp 100k+ at 20%").
//
// We intentionally apply the matched bracket's rate to the *entire*
// subtotal (flat-band rate, not cumulative per-bracket like income tax).
// Cumulative bracketing — where the first 100k is taxed at 11% and
// only the excess at 20% — is a future enhancement.
type Bracketed struct {
	Brackets []Bracket
	Name     string
}

func NewBracketed(name string, brackets []Bracket) *Bracketed {
	return &Bracketed{Name: name, Brackets: brackets}
}

func (r *Bracketed) Apply(subtotal decimal.Decimal) (decimal.Decimal, string) {
	for _, b := range r.Brackets {
		if b.UpTo.IsZero() || subtotal.LessThan(b.UpTo) {
			tax := subtotal.Mul(b.Percent).Div(decimal.NewFromInt(100))
			return tax, r.Name
		}
	}
	return decimal.Zero, r.Name
}

// Compound stacks rules: each rule sees subtotal+sum(prior tax) as its
// own input. Classic Indonesian F&B pattern: 5% service charge first,
// then PPN 11% on (subtotal+service) — total ends up >11% because PPN
// is applied to a higher base.
type Compound struct {
	Steps []Rule
	Name  string
}

func NewCompound(name string, steps ...Rule) *Compound {
	return &Compound{Name: name, Steps: steps}
}

func (r *Compound) Apply(subtotal decimal.Decimal) (decimal.Decimal, string) {
	running := decimal.Zero
	base := subtotal
	for _, step := range r.Steps {
		t, _ := step.Apply(base)
		running = running.Add(t)
		base = base.Add(t)
	}
	return running, r.Name
}

// Zero is a no-op rule — useful for products explicitly tax-exempt.
type Zero struct{ Name string }

func NewZero(name string) *Zero { return &Zero{Name: name} }

func (r *Zero) Apply(_ decimal.Decimal) (decimal.Decimal, string) {
	return decimal.Zero, r.Name
}
