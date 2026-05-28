# kasir

> A web-based POS system in Go + React. Offline-first PWA, multi-terminal real-time sync via WebSocket, pluggable **progressive** tax engine and **rule-based discount engine**, append-only audit log per sale.

`kasir` = Indonesian for "cashier" — but the implementation choices target what makes a POS production-grade: immutable transactions, decimal money math, idempotency keys, offline queueing, optimistic stock locks.

![ci](https://github.com/liliksetyawan/kasir/actions/workflows/ci.yml/badge.svg)

## Why this is interesting

- **Decimal money end-to-end.** `shopspring/decimal` in Go, `decimal.js` in the browser, `NUMERIC(18,4)` in Postgres. No `float64` anywhere on the money path.
- **Append-only sales.** Once a sale is `COMPLETED`, it never changes. A refund or void creates a *new* row with `original_sale_id` pointing back — the audit trail survives.
- **Idempotent POST /sales.** Clients send an `Idempotency-Key` header. Backend dedupes via a `(key → sale_id)` table so a flaky network never charges twice.
- **Optimistic stock locks.** `UPDATE products SET stock = stock - $2, version = version + 1 WHERE id = $1 AND version = $3 AND stock >= $2`. Two terminals racing on the last unit can't oversell.
- **Pluggable tax engine.** Implementations: `Flat` (PPN 11%), `Bracketed` (progressive luxury bands), `Compound` (e.g. 5% service charge → 11% PPN on the new base — the classic Indonesian F&B pattern). Adding a new rule is a struct + one `Apply` method.
- **Pluggable discount engine.** `Percentage`, `Flat` (capped to subtotal), `BOGO` (buy N get M with group math), `MinSpendBonus`, `Coupon` (wraps any other rule with a code activation gate). `ApplyAll` returns an audit trail of every rule that fired.
- **Multi-terminal real-time.** Each `POST /sales` fans out a `sale.completed` event over WebSocket to other terminals on that machine **and** all manager dashboards. Cashiers subscribe to `terminal:<id>`; managers subscribe to `manager` (sees everything).
- **Offline-first PWA.** Service worker caches the catalog. A Dexie outbox queues `POST /sales` requests when the network is down — same idempotency key is reused on the flush so partial-network conditions can't double-create.
- **Cash reconciliation.** Open a session with an opening float; close it with a counted cash total; the server computes `expected = opening + sum(cash_in) - sum(cash_refunds)` and reports the variance.

## Stack

- **Go 1.25** + chi + shared auth service JWT/JWKS + `shopspring/decimal` + pgx v5 + gorilla/websocket
- **PostgreSQL 16** — system of record (ACID for money)
- **React 18** + TypeScript + Vite + Redux Toolkit + Tailwind v3 + Recharts + Dexie
- **PWA** via `vite-plugin-pwa` (Workbox under the hood)
- **testify** — Go unit tests

## Quick start

```bash
# Auth service
cd ../auth
ALLOW_REGISTER_ROLES=true AUTH_AUDIENCE=kasir,internal-services make run

# Backend
cd ../kasir
cp .env.example .env
docker compose up -d        # postgres :5434, redis :6381
make run                    # listens on :8095

# Frontend
cd web && npm install
npm run dev                 # http://localhost:5173 → proxies /api and /ws to :8095
```

Users are owned by the shared auth service. For local development, register
accounts in auth with role `manager` for full access (CRUD, refund, Z-report)
or `cashier` for register-only access, then sign in to kasir with the same
email/password.

Eight demo products are inserted by the first migration (Es Teh, Kopi Hitam, Nasi Goreng, …).

## Architecture

Hexagonal — the domain doesn't import adapters; the use cases depend on `port.*` interfaces, and adapters (postgres, http, ws) implement those interfaces.

```
cmd/server/main.go         — composition root (wires everything together)

internal/
├── domain/                — Product, Sale, SaleLine, Payment, CashSession, errors
├── app/
│   ├── port/              — repository + engine interfaces
│   └── usecase/           — CreateSale, RefundSale, OpenSession, CloseSession, …
└── adapter/
    ├── tax/               — Rule + Flat / Bracketed / Compound / Zero
    ├── discount/          — Rule + Percentage / Flat / BOGO / MinSpendBonus / Coupon
    ├── auth/              — auth-service client + local JWKS verifier
    ├── postgres/          — pgx pool + migration runner + ProductRepo / SaleRepo / SessionRepo / IdempotencyRepo
    ├── http/              — chi router + middleware (auth, role, CORS) + handlers
    └── ws/                — hub + per-topic broadcast + sale publisher

web/src/
├── features/{auth,products,cart,sales,session}/  — Redux Toolkit slices
├── pages/{LoginPage,CashierPage,ManagerPage,ZReportPage}.tsx
├── lib/{api,money,db,outbox,useLiveSales,useOutbox}.ts
└── components/{Shell,Receipt}.tsx
```

## API surface (selected)

| Method | Path | Auth | Notes |
| --- | --- | --- | --- |
| `POST` | `/auth/login` | none | returns JWT + role |
| `GET`  | `/auth/me` | bearer | claims echo |
| `GET`  | `/products` | bearer | catalog |
| `POST` | `/products` | manager | create |
| `PUT`  | `/products/{id}` | manager | update price/name |
| `POST` | `/sales` | bearer | **idempotent** (`Idempotency-Key` header) |
| `GET`  | `/sales` | bearer | `?session_id=…` to scope to a shift |
| `GET`  | `/sales/{id}` | bearer | full sale w/ lines + payments |
| `POST` | `/sales/{id}/refund` | manager | creates negative-mirror sale |
| `POST` | `/sessions` | bearer | open the drawer |
| `POST` | `/sessions/{id}/close` | manager | Z-report payload |
| `GET`  | `/ws?token=…&topic=…` | token query | live sale events |

## The interesting bits, illustrated

### Compound tax (Indonesian F&B)

```go
engine := tax.NewCompound("Service+PPN",
    tax.NewFlat(5, "Service"),
    tax.NewFlat(11, "PPN"),
)
// subtotal 100_000
//   service = 100_000 × 0.05 = 5_000
//   PPN     = (100_000 + 5_000) × 0.11 = 11_550
//   total tax = 16_550 (effective 16.55%, not 16%)
```

### BOGO with group math

```go
// "Buy 2 of SKU 'X' get 1 free." Cart has 5 of X.
//   groups = 5 / (2 + 1) = 1
//   free units = 1 × 1 = 1
// Customer is charged for 4, gets 5.
discount.NewBOGO("X", 2, 1, "BOGO")
```

### Optimistic stock lock

```sql
UPDATE products
   SET stock = stock - $2, version = version + 1, updated_at = NOW()
 WHERE id = $1 AND version = $3 AND stock >= $2
```

If two terminals decrement at the same `version`, exactly one's update affects 0 rows → the use case returns `ErrStockConflict` → the API responds `409` → the client retries with the fresh version. No oversell.

## Testing

```bash
make test           # unit tests (no Postgres needed — use cases run against fakes)
go test ./...       # same, directly
```

24 tests cover the tax engine (flat, progressive, compound, zero), discount engine (percentage, flat, BOGO, min-spend, total capping), domain invariants (complete/refund transitions, cash session close), and the sale use case (idempotency, insufficient stock, tax-on-post-discount, refund creates negative mirror).

## License

MIT
