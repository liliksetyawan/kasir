// Package domain holds kasir's core types: Product, Sale, SaleLine,
// Payment, Refund, CashSession. Money is shopspring/decimal end-to-end
// — never float64. Sales are append-only once COMPLETED: a void or
// refund creates a *new* row linked to the original, never mutates it.
package domain

import "github.com/shopspring/decimal"

// Zero is the canonical zero amount. Use it instead of constructing
// decimal.Zero everywhere — easier to grep, and lets us audit money
// initializations.
var Zero = decimal.Zero

// ToCents converts a decimal money value to integer minor units (cents
// for USD, sen for IDR if we cared, but IDR uses whole units).
// Defensive — rarely needed since we keep decimals end-to-end, but
// useful for serializing to integer-only protocols (e.g. some payment
// gateways).
func ToCents(d decimal.Decimal) int64 {
	return d.Mul(decimal.NewFromInt(100)).IntPart()
}
