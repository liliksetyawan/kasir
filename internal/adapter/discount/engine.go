package discount

import "github.com/shopspring/decimal"

// Engine wraps a slice of Rules so we can hand a single port.DiscountEngine
// to the use case while still letting tests swap the rule set.
type Engine struct {
	Rules []Rule
}

func NewEngine(rules ...Rule) *Engine {
	return &Engine{Rules: rules}
}

// Apply dispatches to ApplyAll so the use case's port stays minimal.
func (e *Engine) Apply(cart *Cart) (decimal.Decimal, []Applied) {
	return ApplyAll(cart, e.Rules)
}
