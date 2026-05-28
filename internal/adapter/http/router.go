package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/liliksetyawan/kasir/internal/adapter/auth"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// Mux wires routes onto a fresh chi router. Public routes (login, health)
// are unauthenticated; everything else is gated by RequireAuth. wsHandler
// is the upgrade endpoint; nil to disable WS.
func (s *Server) Mux(verifier *auth.Client, corsOrigins []string, wsHandler http.HandlerFunc) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.RequestID)
	r.Use(chimw.Recoverer)
	r.Use(CORS(corsOrigins))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Post("/auth/login", s.handleLogin)

	if wsHandler != nil {
		// WS auth is via ?token= query param (browser limitation), handled
		// inside the upgrade handler — not behind RequireAuth.
		r.Get("/ws", wsHandler)
	}

	r.Group(func(r chi.Router) {
		r.Use(RequireAuth(verifier))

		r.Get("/auth/me", s.handleMe)

		// Catalog
		r.Get("/products", s.handleListProducts)
		r.With(RequireRole(domain.RoleManager)).Post("/products", s.handleCreateProduct)
		r.With(RequireRole(domain.RoleManager)).Put("/products/{id}", s.handleUpdateProduct)

		// Sales
		r.Post("/sales", s.handleCreateSale)
		r.Get("/sales", s.handleListSales)
		r.Get("/sales/{id}", s.handleGetSale)
		r.With(RequireRole(domain.RoleManager)).Post("/sales/{id}/refund", s.handleRefundSale)

		// Cash sessions
		r.Post("/sessions", s.handleOpenSession)
		r.Get("/sessions/{id}", s.handleGetSession)
		r.With(RequireRole(domain.RoleManager)).Post("/sessions/{id}/close", s.handleCloseSession)
	})

	return r
}
