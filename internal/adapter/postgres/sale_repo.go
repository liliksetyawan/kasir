package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

type SaleRepo struct {
	pool *pgxpool.Pool
}

func NewSaleRepo(pool *pgxpool.Pool) *SaleRepo {
	return &SaleRepo{pool: pool}
}

// Save inserts header + lines + payments inside one transaction.
func (r *SaleRepo) Save(ctx context.Context, s *domain.Sale) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var origID any
	if s.OriginalSaleID != "" {
		origID = s.OriginalSaleID
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO sales (id, terminal_id, cashier_id, cash_session_id, original_sale_id,
		                   status, subtotal, discount, tax, total, paid, change_due,
		                   created_at, completed_at)
		VALUES ($1,$2,$3,NULLIF($4,'')::uuid,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		s.ID, s.TerminalID, s.CashierID, s.CashSessionID, origID,
		string(s.Status), s.Subtotal, s.Discount, s.Tax, s.Total, s.Paid, s.Change,
		s.CreatedAt, s.CompletedAt,
	); err != nil {
		return err
	}

	for _, l := range s.Lines {
		if _, err := tx.Exec(ctx, `
			INSERT INTO sale_lines (id, sale_id, product_id, sku, name, qty, unit_price, discount, tax, line_total)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			l.ID, s.ID, l.ProductID, l.SKU, l.Name, l.Qty, l.UnitPrice, l.Discount, l.Tax, l.LineTotal,
		); err != nil {
			return err
		}
	}

	for _, p := range s.Payments {
		if _, err := tx.Exec(ctx, `
			INSERT INTO payments (id, sale_id, method, amount, reference, created_at)
			VALUES ($1,$2,$3,$4,NULLIF($5,''),$6)`,
			p.ID, s.ID, string(p.Method), p.Amount, p.Reference, p.CreatedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *SaleRepo) Get(ctx context.Context, id string) (*domain.Sale, error) {
	s := &domain.Sale{}
	var origID *string
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT id, terminal_id, cashier_id, COALESCE(cash_session_id::text,''),
		       original_sale_id::text, status,
		       subtotal, discount, tax, total, paid, change_due,
		       created_at, completed_at
		  FROM sales WHERE id=$1`, id).Scan(
		&s.ID, &s.TerminalID, &s.CashierID, &s.CashSessionID,
		&origID, &status,
		&s.Subtotal, &s.Discount, &s.Tax, &s.Total, &s.Paid, &s.Change,
		&s.CreatedAt, &s.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, port.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if origID != nil {
		s.OriginalSaleID = *origID
	}
	s.Status = domain.SaleStatus(status)

	if err := r.loadLines(ctx, s); err != nil {
		return nil, err
	}
	if err := r.loadPayments(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (r *SaleRepo) List(ctx context.Context, sessionID string) ([]*domain.Sale, error) {
	q := `SELECT id FROM sales`
	var args []any
	if sessionID != "" {
		q += ` WHERE cash_session_id=$1`
		args = append(args, sessionID)
	}
	q += ` ORDER BY created_at DESC LIMIT 200`

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()

	out := make([]*domain.Sale, 0, len(ids))
	for _, id := range ids {
		s, err := r.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *SaleRepo) SetStatus(ctx context.Context, id string, status domain.SaleStatus) error {
	tag, err := r.pool.Exec(ctx, `UPDATE sales SET status=$2 WHERE id=$1`, id, string(status))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return port.ErrNotFound
	}
	return nil
}

// CashTotals returns (sum of positive cash payments, sum of negative cash
// payments) for the session. The split lets the use case display both
// numbers on the Z-report.
func (r *SaleRepo) CashTotals(ctx context.Context, sessionID string) (in, out decimal.Decimal, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT
		  COALESCE(SUM(CASE WHEN p.amount > 0 THEN p.amount ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN p.amount < 0 THEN p.amount ELSE 0 END), 0)
		FROM payments p
		JOIN sales s ON s.id = p.sale_id
		WHERE s.cash_session_id = $1 AND p.method = 'cash'`,
		sessionID,
	).Scan(&in, &out)
	return in, out, err
}

func (r *SaleRepo) loadLines(ctx context.Context, s *domain.Sale) error {
	rows, err := r.pool.Query(ctx, `
		SELECT id, sale_id, product_id, sku, name, qty, unit_price, discount, tax, line_total
		  FROM sale_lines WHERE sale_id=$1 ORDER BY id`, s.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var l domain.SaleLine
		if err := rows.Scan(&l.ID, &l.SaleID, &l.ProductID, &l.SKU, &l.Name, &l.Qty,
			&l.UnitPrice, &l.Discount, &l.Tax, &l.LineTotal); err != nil {
			return err
		}
		s.Lines = append(s.Lines, l)
	}
	return rows.Err()
}

func (r *SaleRepo) loadPayments(ctx context.Context, s *domain.Sale) error {
	rows, err := r.pool.Query(ctx, `
		SELECT id, sale_id, method, amount, COALESCE(reference,''), created_at
		  FROM payments WHERE sale_id=$1 ORDER BY created_at`, s.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p domain.Payment
		var method string
		if err := rows.Scan(&p.ID, &p.SaleID, &method, &p.Amount, &p.Reference, &p.CreatedAt); err != nil {
			return err
		}
		p.Method = domain.PaymentMethod(method)
		s.Payments = append(s.Payments, p)
	}
	return rows.Err()
}
