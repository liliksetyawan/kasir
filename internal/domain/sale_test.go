package domain_test

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/liliksetyawan/kasir/internal/domain"
)

func newSale() *domain.Sale {
	return &domain.Sale{Status: domain.StatusOpen}
}

func TestComplete_HappyPath(t *testing.T) {
	s := newSale()
	require.NoError(t, s.AddLine(domain.SaleLine{
		ProductID: "p1", Qty: 2, UnitPrice: decimal.NewFromInt(10000),
	}))
	s.Total = decimal.NewFromInt(20000)
	require.NoError(t, s.AddPayment(domain.Payment{Amount: decimal.NewFromInt(25000)}))

	require.NoError(t, s.Complete())
	assert.Equal(t, domain.StatusCompleted, s.Status)
	assert.Equal(t, "5000", s.Change.String())
}

func TestComplete_RejectsEmptyCart(t *testing.T) {
	s := newSale()
	assert.ErrorIs(t, s.Complete(), domain.ErrEmptyCart)
}

func TestComplete_RejectsUnderpaid(t *testing.T) {
	s := newSale()
	require.NoError(t, s.AddLine(domain.SaleLine{
		ProductID: "p1", Qty: 1, UnitPrice: decimal.NewFromInt(20000),
	}))
	s.Total = decimal.NewFromInt(20000)
	require.NoError(t, s.AddPayment(domain.Payment{Amount: decimal.NewFromInt(10000)}))
	assert.ErrorIs(t, s.Complete(), domain.ErrUnderpaid)
}

func TestAddLine_AfterComplete_Rejected(t *testing.T) {
	s := newSale()
	s.Status = domain.StatusCompleted
	err := s.AddLine(domain.SaleLine{Qty: 1, UnitPrice: decimal.NewFromInt(100)})
	assert.ErrorIs(t, err, domain.ErrAlreadyCompleted)
}

func TestMarkRefunded_FromOpen_Rejected(t *testing.T) {
	s := newSale()
	assert.ErrorIs(t, s.MarkRefunded(), domain.ErrCannotRefundOpenSale)
}

func TestMarkRefunded_FromCompleted_Succeeds(t *testing.T) {
	s := newSale()
	s.Status = domain.StatusCompleted
	require.NoError(t, s.MarkRefunded())
	assert.Equal(t, domain.StatusRefunded, s.Status)
}

func TestCashSession_Close(t *testing.T) {
	c := &domain.CashSession{OpeningFloat: decimal.NewFromInt(100000)}
	require.NoError(t, c.Close(decimal.NewFromInt(450000), decimal.NewFromInt(440000)))
	assert.False(t, c.IsOpen())
	require.NotNil(t, c.Variance)
	assert.Equal(t, "10000", c.Variance.String())
}

func TestCashSession_DoubleClose_Rejected(t *testing.T) {
	c := &domain.CashSession{OpeningFloat: decimal.NewFromInt(100000)}
	require.NoError(t, c.Close(decimal.NewFromInt(100000), decimal.NewFromInt(100000)))
	err := c.Close(decimal.NewFromInt(100000), decimal.NewFromInt(100000))
	assert.ErrorIs(t, err, domain.ErrSessionAlreadyClosed)
}
