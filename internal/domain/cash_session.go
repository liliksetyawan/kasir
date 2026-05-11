package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// CashSession represents one cashier shift on one terminal. Opens with
// an initial cash float (modal), closes with counted cash. The variance
// = counted - expected; non-zero variance is an audit signal.
type CashSession struct {
	ID            string
	TerminalID    string
	OpenedBy      string // cashier user id
	OpenedAt      time.Time
	OpeningFloat  decimal.Decimal
	ClosedAt      *time.Time
	CountedCash   *decimal.Decimal // null while open
	ExpectedCash  *decimal.Decimal // computed at close: opening + cash payments - cash refunds
	Variance      *decimal.Decimal // counted - expected
}

var (
	ErrSessionAlreadyClosed = errors.New("cash session: already closed")
	ErrInvalidFloat         = errors.New("cash session: opening float must be >= 0")
)

// IsOpen returns true while the session is still active.
func (c *CashSession) IsOpen() bool { return c.ClosedAt == nil }

// Close finalizes the session with the counted cash and expected cash
// derived from sales/refunds. Sets variance.
func (c *CashSession) Close(counted, expected decimal.Decimal) error {
	if !c.IsOpen() {
		return ErrSessionAlreadyClosed
	}
	now := time.Now().UTC()
	variance := counted.Sub(expected)
	c.ClosedAt = &now
	c.CountedCash = &counted
	c.ExpectedCash = &expected
	c.Variance = &variance
	return nil
}
