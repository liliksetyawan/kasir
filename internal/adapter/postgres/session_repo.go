package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

type CashSessionRepo struct {
	pool *pgxpool.Pool
}

func NewCashSessionRepo(pool *pgxpool.Pool) *CashSessionRepo {
	return &CashSessionRepo{pool: pool}
}

// Save is upsert-on-id: insert on first save, update closing fields when
// re-saved after Close().
func (r *CashSessionRepo) Save(ctx context.Context, c *domain.CashSession) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO cash_sessions (id, terminal_id, opened_by, opened_at, opening_float,
		                           closed_at, counted_cash, expected_cash, variance)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (id) DO UPDATE SET
		  closed_at=EXCLUDED.closed_at,
		  counted_cash=EXCLUDED.counted_cash,
		  expected_cash=EXCLUDED.expected_cash,
		  variance=EXCLUDED.variance`,
		c.ID, c.TerminalID, c.OpenedBy, c.OpenedAt, c.OpeningFloat,
		c.ClosedAt, c.CountedCash, c.ExpectedCash, c.Variance,
	)
	return err
}

func (r *CashSessionRepo) Get(ctx context.Context, id string) (*domain.CashSession, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, terminal_id, opened_by, opened_at, opening_float,
		       closed_at, counted_cash, expected_cash, variance
		  FROM cash_sessions WHERE id=$1`, id)
	return scanSession(row)
}

func (r *CashSessionRepo) OpenByTerminal(ctx context.Context, terminalID string) (*domain.CashSession, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, terminal_id, opened_by, opened_at, opening_float,
		       closed_at, counted_cash, expected_cash, variance
		  FROM cash_sessions WHERE terminal_id=$1 AND closed_at IS NULL
		  ORDER BY opened_at DESC LIMIT 1`, terminalID)
	return scanSession(row)
}

func scanSession(row scanner) (*domain.CashSession, error) {
	c := &domain.CashSession{}
	err := row.Scan(&c.ID, &c.TerminalID, &c.OpenedBy, &c.OpenedAt, &c.OpeningFloat,
		&c.ClosedAt, &c.CountedCash, &c.ExpectedCash, &c.Variance)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, port.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// IdempotencyRepo implements port.IdempotencyRepo using the
// idempotency_keys table.
type IdempotencyRepo struct {
	pool *pgxpool.Pool
}

func NewIdempotencyRepo(pool *pgxpool.Pool) *IdempotencyRepo {
	return &IdempotencyRepo{pool: pool}
}

func (r *IdempotencyRepo) Lookup(ctx context.Context, key string) (string, error) {
	var saleID string
	err := r.pool.QueryRow(ctx,
		`SELECT sale_id::text FROM idempotency_keys WHERE key=$1`, key,
	).Scan(&saleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return saleID, err
}

func (r *IdempotencyRepo) Save(ctx context.Context, key, saleID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO idempotency_keys (key, sale_id) VALUES ($1,$2)
		ON CONFLICT (key) DO NOTHING`, key, saleID)
	return err
}
