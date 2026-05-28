// Command server is the kasir API binary. Wires config → DB pool →
// migrations → repos → use cases → HTTP server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/liliksetyawan/kasir/internal/adapter/auth"
	"github.com/liliksetyawan/kasir/internal/adapter/discount"
	khttp "github.com/liliksetyawan/kasir/internal/adapter/http"
	"github.com/liliksetyawan/kasir/internal/adapter/postgres"
	"github.com/liliksetyawan/kasir/internal/adapter/tax"
	"github.com/liliksetyawan/kasir/internal/adapter/ws"
	"github.com/liliksetyawan/kasir/internal/app/usecase"
	"github.com/liliksetyawan/kasir/internal/config"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.PostgresDSN())
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, log); err != nil {
		return err
	}

	// Repos
	products := postgres.NewProductRepo(pool)
	sales := postgres.NewSaleRepo(pool)
	sessions := postgres.NewCashSessionRepo(pool)
	idem := postgres.NewIdempotencyRepo(pool)

	// Auth: login is delegated to the shared auth service. Request-time
	// authorization verifies EdDSA access tokens locally from cached JWKS.
	authClient, err := auth.NewClient(cfg.AuthBaseURL, cfg.AuthIssuer, cfg.AuthAudience, cfg.AuthJWKSCacheTTL)
	if err != nil {
		return err
	}

	// Engines: default Indonesian config — PPN 11% flat tax. Discount
	// engine starts empty; manager UI can add rules later. The chosen
	// defaults match cfg.DefaultTaxRate so the env var actually does
	// something on a fresh install.
	taxEngine := tax.NewFlat(cfg.DefaultTaxRate, "PPN")
	discountEngine := discount.NewEngine()

	// WS hub + publisher. Hub holds connections; publisher wraps it as
	// the SalePublisher interface the use case talks to.
	hub := ws.NewHub(log)
	publisher := &ws.SalePublisher{Hub: hub}

	// Use cases
	saleUC := &usecase.SaleUseCase{
		Sales:       sales,
		Products:    products,
		Sessions:    sessions,
		Idempotency: idem,
		Tax:         taxEngine,
		Discounts:   discountEngine,
		Publisher:   publisher,
	}
	productUC := &usecase.ProductUseCase{Repo: products}
	sessionUC := &usecase.CashSessionUseCase{Sessions: sessions, Sales: sales}
	authUC := &usecase.AuthUseCase{Client: authClient}

	srv := &khttp.Server{
		Auth: authUC, Sales: saleUC, Products: productUC, Sessions: sessionUC,
	}
	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Mux(authClient, cfg.CORSOrigins, hub.Handler(authClient)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("kasir listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel2()
	return httpSrv.Shutdown(shutdownCtx)
}
