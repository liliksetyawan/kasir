-- Schema for kasir. Money columns are NUMERIC(18,4) — wide enough for
-- IDR (no fractional units) up to 99 trillion, with headroom. App layer
-- uses shopspring/decimal so we never lose precision.

CREATE TABLE IF NOT EXISTS categories (
    id           UUID        PRIMARY KEY,
    name         TEXT        NOT NULL,
    tax_rule_id  UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tax_rules (
    id      UUID PRIMARY KEY,
    name    TEXT NOT NULL,
    -- kind: "flat" | "bracketed" | "compound" | "category"
    kind    TEXT NOT NULL,
    -- Config payload varies by kind. Schemas validated app-side.
    config  JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS discount_rules (
    id      UUID PRIMARY KEY,
    name    TEXT NOT NULL,
    -- kind: "percentage" | "flat" | "bogo" | "min_spend_bonus" | "coupon"
    kind    TEXT NOT NULL,
    config  JSONB NOT NULL,
    -- Optional coupon code that activates this rule.
    code    TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS products (
    id            UUID         PRIMARY KEY,
    sku           TEXT         UNIQUE NOT NULL,
    name          TEXT         NOT NULL,
    category_id   UUID         REFERENCES categories(id),
    unit_price    NUMERIC(18,4) NOT NULL CHECK (unit_price >= 0),
    stock         INTEGER      NOT NULL DEFAULT 0 CHECK (stock >= 0),
    version       INTEGER      NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id);

CREATE TABLE IF NOT EXISTS cash_sessions (
    id              UUID         PRIMARY KEY,
    terminal_id     TEXT         NOT NULL,
    opened_by       TEXT         NOT NULL,
    opened_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    opening_float   NUMERIC(18,4) NOT NULL CHECK (opening_float >= 0),
    closed_at       TIMESTAMPTZ,
    counted_cash    NUMERIC(18,4),
    expected_cash   NUMERIC(18,4),
    variance        NUMERIC(18,4)
);
CREATE INDEX IF NOT EXISTS idx_cash_sessions_terminal_open
    ON cash_sessions(terminal_id) WHERE closed_at IS NULL;

CREATE TABLE IF NOT EXISTS sales (
    id                UUID         PRIMARY KEY,
    terminal_id       TEXT         NOT NULL,
    cashier_id        TEXT         NOT NULL,
    cash_session_id   UUID         REFERENCES cash_sessions(id),
    original_sale_id  UUID         REFERENCES sales(id), -- refund/void rows point back
    status            TEXT         NOT NULL,
    subtotal          NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount          NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax               NUMERIC(18,4) NOT NULL DEFAULT 0,
    total             NUMERIC(18,4) NOT NULL DEFAULT 0,
    paid              NUMERIC(18,4) NOT NULL DEFAULT 0,
    change_due        NUMERIC(18,4) NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    completed_at      TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_sales_session ON sales(cash_session_id);
CREATE INDEX IF NOT EXISTS idx_sales_completed_at ON sales(completed_at DESC);

CREATE TABLE IF NOT EXISTS sale_lines (
    id          UUID         PRIMARY KEY,
    sale_id     UUID         NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    product_id  UUID         NOT NULL,
    sku         TEXT         NOT NULL,
    name        TEXT         NOT NULL,
    qty         INTEGER      NOT NULL CHECK (qty > 0),
    unit_price  NUMERIC(18,4) NOT NULL,
    discount    NUMERIC(18,4) NOT NULL DEFAULT 0,
    tax         NUMERIC(18,4) NOT NULL DEFAULT 0,
    line_total  NUMERIC(18,4) NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sale_lines_sale ON sale_lines(sale_id);

CREATE TABLE IF NOT EXISTS payments (
    id          UUID         PRIMARY KEY,
    sale_id     UUID         NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    method      TEXT         NOT NULL,
    amount      NUMERIC(18,4) NOT NULL CHECK (amount > 0),
    reference   TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payments_sale ON payments(sale_id);

-- Server-side idempotency for POST /sales. The client sends an
-- Idempotency-Key header; the server stores (key → sale_id) so a
-- network retry returns the same sale instead of double-creating.
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key         TEXT         PRIMARY KEY,
    sale_id     UUID         NOT NULL REFERENCES sales(id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- Demo seed data ---------------------------------------------------------
INSERT INTO categories (id, name)
VALUES
  ('00000000-0000-0000-0000-000000000001', 'Beverage'),
  ('00000000-0000-0000-0000-000000000002', 'Snack'),
  ('00000000-0000-0000-0000-000000000003', 'Meal')
ON CONFLICT DO NOTHING;

INSERT INTO products (id, sku, name, category_id, unit_price, stock)
VALUES
  ('00000000-0000-0000-1000-000000000001', 'BVG-001', 'Es Teh',         '00000000-0000-0000-0000-000000000001',  5000, 100),
  ('00000000-0000-0000-1000-000000000002', 'BVG-002', 'Kopi Hitam',     '00000000-0000-0000-0000-000000000001', 12000, 100),
  ('00000000-0000-0000-1000-000000000003', 'BVG-003', 'Air Mineral',    '00000000-0000-0000-0000-000000000001',  3000,  50),
  ('00000000-0000-0000-1000-000000000004', 'SNK-001', 'Pisang Goreng',  '00000000-0000-0000-0000-000000000002', 10000,  30),
  ('00000000-0000-0000-1000-000000000005', 'SNK-002', 'Kerupuk',        '00000000-0000-0000-0000-000000000002',  5000,  40),
  ('00000000-0000-0000-1000-000000000006', 'MEL-001', 'Nasi Goreng',    '00000000-0000-0000-0000-000000000003', 25000,  20),
  ('00000000-0000-0000-1000-000000000007', 'MEL-002', 'Mie Ayam',       '00000000-0000-0000-0000-000000000003', 22000,  20),
  ('00000000-0000-0000-1000-000000000008', 'MEL-003', 'Soto Ayam',      '00000000-0000-0000-0000-000000000003', 28000,  15)
ON CONFLICT (sku) DO NOTHING;
