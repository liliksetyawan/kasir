package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/app/usecase"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// Server bundles all the use cases the handlers need. main.go constructs
// one, calls Mux() to get the http.Handler, and starts the server.
type Server struct {
	Auth     *usecase.AuthUseCase
	Sales    *usecase.SaleUseCase
	Products *usecase.ProductUseCase
	Sessions *usecase.CashSessionUseCase
}

// --- auth ---

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	TOTPCode string `json:"totp_code,omitempty"`
}

type loginResp struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      userResp  `json:"user"`
}

type userResp struct {
	ID       string      `json:"id"`
	Username string      `json:"username"`
	Role     domain.Role `json:"role"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	res, err := s.Auth.Login(r.Context(), req.Email, req.Password, req.TOTPCode)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	writeJSON(w, http.StatusOK, loginResp{
		Token:     res.Token,
		ExpiresAt: res.ExpiresAt,
		User:      userResp{ID: res.User.ID, Username: res.User.Username, Role: res.User.Role},
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	c := FromContext(r.Context())
	writeJSON(w, http.StatusOK, userResp{ID: c.Subject, Username: c.Subject, Role: c.PrimaryRole()})
}

// --- products ---

type productResp struct {
	ID         string          `json:"id"`
	SKU        string          `json:"sku"`
	Name       string          `json:"name"`
	CategoryID string          `json:"category_id,omitempty"`
	UnitPrice  decimal.Decimal `json:"unit_price"`
	Stock      int             `json:"stock"`
	Version    int             `json:"version"`
}

func toProductResp(p *domain.Product) productResp {
	return productResp{
		ID: p.ID, SKU: p.SKU, Name: p.Name, CategoryID: p.CategoryID,
		UnitPrice: p.UnitPrice, Stock: p.Stock, Version: p.Version,
	}
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	items, err := s.Products.List(r.Context())
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	out := make([]productResp, 0, len(items))
	for _, p := range items {
		out = append(out, toProductResp(p))
	}
	writeJSON(w, http.StatusOK, out)
}

type productReq struct {
	SKU        string          `json:"sku"`
	Name       string          `json:"name"`
	CategoryID string          `json:"category_id"`
	UnitPrice  decimal.Decimal `json:"unit_price"`
	Stock      int             `json:"stock"`
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req productReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	p := &domain.Product{
		SKU: req.SKU, Name: req.Name, CategoryID: req.CategoryID,
		UnitPrice: req.UnitPrice, Stock: req.Stock,
	}
	if err := s.Products.Create(r.Context(), p); err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toProductResp(p))
}

func (s *Server) handleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	existing, err := s.Products.Get(r.Context(), id)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	var req productReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	existing.SKU = req.SKU
	existing.Name = req.Name
	existing.CategoryID = req.CategoryID
	existing.UnitPrice = req.UnitPrice
	if err := s.Products.Update(r.Context(), existing); err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductResp(existing))
}

// --- sales ---

type saleLineReq struct {
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
}

type salePaymentReq struct {
	Method    domain.PaymentMethod `json:"method"`
	Amount    decimal.Decimal      `json:"amount"`
	Reference string               `json:"reference,omitempty"`
}

type createSaleReq struct {
	TerminalID    string           `json:"terminal_id"`
	CashSessionID string           `json:"cash_session_id"`
	Lines         []saleLineReq    `json:"lines"`
	Payments      []salePaymentReq `json:"payments"`
}

func (s *Server) handleCreateSale(w http.ResponseWriter, r *http.Request) {
	c := FromContext(r.Context())
	var req createSaleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	uc := usecase.NewSaleRequest{
		TerminalID:     req.TerminalID,
		CashierID:      c.Subject,
		CashSessionID:  req.CashSessionID,
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
	}
	for _, l := range req.Lines {
		uc.Lines = append(uc.Lines, usecase.NewSaleLine{ProductID: l.ProductID, Qty: l.Qty})
	}
	for _, p := range req.Payments {
		uc.Payments = append(uc.Payments, usecase.NewSalePayment{
			Method: p.Method, Amount: p.Amount, Reference: p.Reference,
		})
	}
	sale, err := s.Sales.CreateSale(r.Context(), uc)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSaleResp(sale))
}

func (s *Server) handleGetSale(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sale, err := s.Sales.Get(r.Context(), id)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSaleResp(sale))
}

func (s *Server) handleListSales(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	sales, err := s.Sales.List(r.Context(), sessionID)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	out := make([]saleResp, 0, len(sales))
	for _, sale := range sales {
		out = append(out, toSaleResp(sale))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleRefundSale(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c := FromContext(r.Context())
	refund, err := s.Sales.RefundSale(r.Context(), id, c.Subject)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSaleResp(refund))
}

// --- cash sessions ---

type openSessionReq struct {
	TerminalID   string          `json:"terminal_id"`
	OpeningFloat decimal.Decimal `json:"opening_float"`
}

func (s *Server) handleOpenSession(w http.ResponseWriter, r *http.Request) {
	c := FromContext(r.Context())
	var req openSessionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	sess, err := s.Sessions.Open(r.Context(), usecase.OpenSessionRequest{
		TerminalID:   req.TerminalID,
		OpenedBy:     c.Subject,
		OpeningFloat: req.OpeningFloat,
	})
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSessionResp(sess))
}

type closeSessionReq struct {
	CountedCash decimal.Decimal `json:"counted_cash"`
}

type closeSessionResp struct {
	Session      sessionResp     `json:"session"`
	CashIn       decimal.Decimal `json:"cash_in"`
	CashOut      decimal.Decimal `json:"cash_out"`
	ExpectedCash decimal.Decimal `json:"expected_cash"`
	CountedCash  decimal.Decimal `json:"counted_cash"`
	Variance     decimal.Decimal `json:"variance"`
}

func (s *Server) handleCloseSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req closeSessionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	res, err := s.Sessions.Close(r.Context(), id, req.CountedCash)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusOK, closeSessionResp{
		Session:      toSessionResp(res.Session),
		CashIn:       res.CashIn,
		CashOut:      res.CashOut,
		ExpectedCash: res.ExpectedCash,
		CountedCash:  res.CountedCash,
		Variance:     res.Variance,
	})
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sess, err := s.Sessions.Get(r.Context(), id)
	if err != nil {
		writeErrorFor(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSessionResp(sess))
}

// --- response helpers ---

type sessionResp struct {
	ID           string           `json:"id"`
	TerminalID   string           `json:"terminal_id"`
	OpenedBy     string           `json:"opened_by"`
	OpenedAt     time.Time        `json:"opened_at"`
	OpeningFloat decimal.Decimal  `json:"opening_float"`
	ClosedAt     *time.Time       `json:"closed_at,omitempty"`
	CountedCash  *decimal.Decimal `json:"counted_cash,omitempty"`
	ExpectedCash *decimal.Decimal `json:"expected_cash,omitempty"`
	Variance     *decimal.Decimal `json:"variance,omitempty"`
}

func toSessionResp(c *domain.CashSession) sessionResp {
	return sessionResp{
		ID: c.ID, TerminalID: c.TerminalID, OpenedBy: c.OpenedBy,
		OpenedAt: c.OpenedAt, OpeningFloat: c.OpeningFloat,
		ClosedAt: c.ClosedAt, CountedCash: c.CountedCash,
		ExpectedCash: c.ExpectedCash, Variance: c.Variance,
	}
}

type saleLineResp struct {
	ID        string          `json:"id"`
	ProductID string          `json:"product_id"`
	SKU       string          `json:"sku"`
	Name      string          `json:"name"`
	Qty       int             `json:"qty"`
	UnitPrice decimal.Decimal `json:"unit_price"`
	Discount  decimal.Decimal `json:"discount"`
	Tax       decimal.Decimal `json:"tax"`
	LineTotal decimal.Decimal `json:"line_total"`
}

type salePaymentResp struct {
	ID        string               `json:"id"`
	Method    domain.PaymentMethod `json:"method"`
	Amount    decimal.Decimal      `json:"amount"`
	Reference string               `json:"reference,omitempty"`
	CreatedAt time.Time            `json:"created_at"`
}

type saleResp struct {
	ID             string            `json:"id"`
	TerminalID     string            `json:"terminal_id"`
	CashierID      string            `json:"cashier_id"`
	CashSessionID  string            `json:"cash_session_id,omitempty"`
	OriginalSaleID string            `json:"original_sale_id,omitempty"`
	Status         domain.SaleStatus `json:"status"`
	Subtotal       decimal.Decimal   `json:"subtotal"`
	Discount       decimal.Decimal   `json:"discount"`
	Tax            decimal.Decimal   `json:"tax"`
	Total          decimal.Decimal   `json:"total"`
	Paid           decimal.Decimal   `json:"paid"`
	Change         decimal.Decimal   `json:"change"`
	Lines          []saleLineResp    `json:"lines"`
	Payments       []salePaymentResp `json:"payments"`
	CreatedAt      time.Time         `json:"created_at"`
	CompletedAt    *time.Time        `json:"completed_at,omitempty"`
}

func toSaleResp(s *domain.Sale) saleResp {
	out := saleResp{
		ID: s.ID, TerminalID: s.TerminalID, CashierID: s.CashierID,
		CashSessionID: s.CashSessionID, OriginalSaleID: s.OriginalSaleID,
		Status:   s.Status,
		Subtotal: s.Subtotal, Discount: s.Discount, Tax: s.Tax, Total: s.Total,
		Paid: s.Paid, Change: s.Change,
		CreatedAt: s.CreatedAt, CompletedAt: s.CompletedAt,
	}
	for _, l := range s.Lines {
		out.Lines = append(out.Lines, saleLineResp{
			ID: l.ID, ProductID: l.ProductID, SKU: l.SKU, Name: l.Name,
			Qty: l.Qty, UnitPrice: l.UnitPrice, Discount: l.Discount,
			Tax: l.Tax, LineTotal: l.LineTotal,
		})
	}
	for _, p := range s.Payments {
		out.Payments = append(out.Payments, salePaymentResp{
			ID: p.ID, Method: p.Method, Amount: p.Amount,
			Reference: p.Reference, CreatedAt: p.CreatedAt,
		})
	}
	return out
}
