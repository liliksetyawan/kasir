package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// SaleStatus is the lifecycle of a sale:
//
//	OPEN       → cart being assembled (mutable)
//	COMPLETED  → paid and finalized (IMMUTABLE from this point)
//	VOIDED     → completed-then-voided (a *new* row records the void
//	             with a reference back to this one; this row stays
//	             COMPLETED for audit)
//	REFUNDED   → marker on the original after a refund row was created
type SaleStatus string

const (
	StatusOpen      SaleStatus = "OPEN"
	StatusCompleted SaleStatus = "COMPLETED"
	StatusVoided    SaleStatus = "VOIDED"
	StatusRefunded  SaleStatus = "REFUNDED"
)

// Sale is a transaction header. Refund/void rows have OriginalSaleID
// pointing back at the sale they reverse, and negative monetary fields.
type Sale struct {
	ID             string
	TerminalID     string
	CashierID      string
	CashSessionID  string
	OriginalSaleID string // populated on refund/void sales only
	Status         SaleStatus

	Subtotal   decimal.Decimal // sum of line totals before tax / discount
	Discount   decimal.Decimal // total cart-level + line discounts applied
	Tax        decimal.Decimal // sum of tax across lines
	Total      decimal.Decimal // subtotal - discount + tax
	Paid       decimal.Decimal // sum of payments
	Change     decimal.Decimal // paid - total (cash sales)

	Lines    []SaleLine
	Payments []Payment

	CreatedAt   time.Time
	CompletedAt *time.Time
}

// SaleLine is one product on the receipt. Prices are *snapshotted* at
// sale time so price changes on the product after the sale don't
// retroactively rewrite history.
type SaleLine struct {
	ID         string
	SaleID     string
	ProductID  string
	SKU        string
	Name       string
	Qty        int
	UnitPrice  decimal.Decimal // snapshot
	Discount   decimal.Decimal // applied to this line
	Tax        decimal.Decimal // tax allocated to this line
	LineTotal  decimal.Decimal // qty*unit_price - discount + tax
}

// PaymentMethod enumerates how the customer paid.
type PaymentMethod string

const (
	PaymentCash    PaymentMethod = "cash"
	PaymentCard    PaymentMethod = "card"
	PaymentQRIS    PaymentMethod = "qris"
	PaymentEwallet PaymentMethod = "ewallet"
)

// Payment is one tender on a sale. A sale may have multiple (split-tender:
// part cash, part card).
type Payment struct {
	ID        string
	SaleID    string
	Method    PaymentMethod
	Amount    decimal.Decimal
	Reference string // external reference (card auth code, QRIS txn id)
	CreatedAt time.Time
}

// --- domain invariants ---

var (
	ErrEmptyCart            = errors.New("sale: cart is empty")
	ErrInvalidTransition    = errors.New("sale: invalid status transition")
	ErrUnderpaid            = errors.New("sale: payments do not cover total")
	ErrAlreadyCompleted     = errors.New("sale: already completed (immutable)")
	ErrCannotRefundOpenSale = errors.New("sale: cannot refund a sale that is not COMPLETED")
	ErrInsufficientStock    = errors.New("sale: insufficient stock for one or more lines")
	ErrInvalidQty           = errors.New("sale: line qty must be > 0")
	ErrInvalidPayment       = errors.New("sale: payment amount must be > 0")
)

// Complete marks the sale COMPLETED. Requires non-empty cart and
// payments covering Total. Sets CompletedAt. After this point Lines /
// Payments are read-only.
func (s *Sale) Complete() error {
	if s.Status != StatusOpen {
		return ErrInvalidTransition
	}
	if len(s.Lines) == 0 {
		return ErrEmptyCart
	}
	if s.Paid.LessThan(s.Total) {
		return ErrUnderpaid
	}
	now := time.Now().UTC()
	s.Status = StatusCompleted
	s.CompletedAt = &now
	s.Change = s.Paid.Sub(s.Total)
	return nil
}

// MarkRefunded is called on the *original* sale when a refund row is
// created. The refund Sale itself is a separate row with negative totals.
func (s *Sale) MarkRefunded() error {
	if s.Status != StatusCompleted {
		return ErrCannotRefundOpenSale
	}
	s.Status = StatusRefunded
	return nil
}

// AddLine appends a product line. Recomputes Subtotal / Total.
// Tax + discount are applied later by the engines.
func (s *Sale) AddLine(line SaleLine) error {
	if s.Status != StatusOpen {
		return ErrAlreadyCompleted
	}
	if line.Qty <= 0 {
		return ErrInvalidQty
	}
	line.LineTotal = line.UnitPrice.Mul(decimal.NewFromInt(int64(line.Qty)))
	s.Lines = append(s.Lines, line)
	s.recompute()
	return nil
}

// AddPayment appends a tender.
func (s *Sale) AddPayment(p Payment) error {
	if s.Status != StatusOpen {
		return ErrAlreadyCompleted
	}
	if p.Amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPayment
	}
	s.Payments = append(s.Payments, p)
	s.Paid = s.Paid.Add(p.Amount)
	return nil
}

// recompute updates Subtotal, Tax, Total from the current Lines. Caller
// applies discounts + taxes via the engines before Complete().
func (s *Sale) recompute() {
	sub := decimal.Zero
	tax := decimal.Zero
	disc := decimal.Zero
	for _, l := range s.Lines {
		sub = sub.Add(l.UnitPrice.Mul(decimal.NewFromInt(int64(l.Qty))))
		tax = tax.Add(l.Tax)
		disc = disc.Add(l.Discount)
	}
	s.Subtotal = sub
	s.Tax = tax
	s.Discount = disc
	s.Total = sub.Sub(disc).Add(tax)
}
