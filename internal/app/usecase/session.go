package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// CashSessionUseCase handles drawer open/close and Z-report computation.
type CashSessionUseCase struct {
	Sessions port.CashSessionRepo
	Sales    port.SaleRepo
}

type OpenSessionRequest struct {
	TerminalID   string
	OpenedBy     string
	OpeningFloat decimal.Decimal
}

var ErrSessionAlreadyOpen = errors.New("usecase: terminal already has an open session")

func (u *CashSessionUseCase) Open(ctx context.Context, req OpenSessionRequest) (*domain.CashSession, error) {
	if req.OpeningFloat.IsNegative() {
		return nil, domain.ErrInvalidFloat
	}
	// Refuse to open a second session on a terminal that already has one
	// running — keeps the (terminal_id) WHERE closed_at IS NULL partial
	// index honest.
	existing, err := u.Sessions.OpenByTerminal(ctx, req.TerminalID)
	if err == nil && existing != nil {
		return nil, ErrSessionAlreadyOpen
	}
	if err != nil && !errors.Is(err, port.ErrNotFound) {
		return nil, err
	}

	s := &domain.CashSession{
		ID:           uuid.NewString(),
		TerminalID:   req.TerminalID,
		OpenedBy:     req.OpenedBy,
		OpenedAt:     time.Now().UTC(),
		OpeningFloat: req.OpeningFloat,
	}
	if err := u.Sessions.Save(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

// CloseSessionResult is the Z-report payload — what the manager prints
// at end-of-shift.
type CloseSessionResult struct {
	Session      *domain.CashSession
	CashIn       decimal.Decimal // sum of cash payments during session
	CashOut      decimal.Decimal // sum of cash refunds during session
	ExpectedCash decimal.Decimal // opening + in - out
	CountedCash  decimal.Decimal
	Variance     decimal.Decimal
}

func (u *CashSessionUseCase) Close(ctx context.Context, sessionID string, counted decimal.Decimal) (*CloseSessionResult, error) {
	s, err := u.Sessions.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if !s.IsOpen() {
		return nil, domain.ErrSessionAlreadyClosed
	}

	in, out, err := u.Sales.CashTotals(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	// out is reported as negative-amounts sum (refund payments are
	// stored negative), so expected = opening + in + out.
	expected := s.OpeningFloat.Add(in).Add(out)

	if err := s.Close(counted, expected); err != nil {
		return nil, err
	}
	if err := u.Sessions.Save(ctx, s); err != nil {
		return nil, err
	}

	return &CloseSessionResult{
		Session:      s,
		CashIn:       in,
		CashOut:      out,
		ExpectedCash: expected,
		CountedCash:  counted,
		Variance:     counted.Sub(expected),
	}, nil
}

func (u *CashSessionUseCase) Get(ctx context.Context, id string) (*domain.CashSession, error) {
	return u.Sessions.Get(ctx, id)
}
