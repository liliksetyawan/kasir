package ws

import (
	"context"
	"encoding/json"

	"github.com/liliksetyawan/kasir/internal/domain"
)

// SalePublisher adapts the Hub to the usecase.SalePublisher interface.
// It fans a single sale event out to both the originating terminal's
// topic *and* the manager dashboard.
type SalePublisher struct {
	Hub *Hub
}

// salePayload is the trimmed-down sale shape we send over WS. The full
// sale is fetchable via REST if a client wants line detail; the live
// feed is for header info (totals, status changes).
type salePayload struct {
	ID            string `json:"id"`
	TerminalID    string `json:"terminal_id"`
	CashierID     string `json:"cashier_id"`
	CashSessionID string `json:"cash_session_id,omitempty"`
	Status        string `json:"status"`
	Total         string `json:"total"`
	IsRefund      bool   `json:"is_refund"`
	CreatedAt     string `json:"created_at"`
}

func (p *SalePublisher) PublishSaleCompleted(ctx context.Context, s *domain.Sale) {
	payload := salePayload{
		ID:            s.ID,
		TerminalID:    s.TerminalID,
		CashierID:     s.CashierID,
		CashSessionID: s.CashSessionID,
		Status:        string(s.Status),
		Total:         s.Total.String(),
		IsRefund:      s.OriginalSaleID != "",
		CreatedAt:     s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	env := Envelope{Type: "sale.completed", Data: data}
	p.Hub.Broadcast("terminal:"+s.TerminalID, env)
}
