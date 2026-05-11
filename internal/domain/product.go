package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Product is what's on the shelf. UnitPrice is the *gross* price the
// customer sees on the tag. Tax + discount engines work on this.
type Product struct {
	ID         string
	SKU        string
	Name       string
	CategoryID string
	UnitPrice  decimal.Decimal
	// Stock is the on-hand count. Optimistic-locked at deduction time.
	Stock     int
	Version   int // optimistic concurrency token
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Category groups products and carries the default tax rule.
// (Per-product overrides live on Product.TaxRuleID — added in Phase 2.)
type Category struct {
	ID        string
	Name      string
	TaxRuleID string // empty = inherit default
}
