package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

type ProductRepo struct {
	pool *pgxpool.Pool
}

func NewProductRepo(pool *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{pool: pool}
}

const productCols = `id, sku, name, category_id, unit_price, stock, version, created_at, updated_at`

func (r *ProductRepo) Get(ctx context.Context, id string) (*domain.Product, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+productCols+` FROM products WHERE id=$1`, id)
	return scanProduct(row)
}

func (r *ProductRepo) GetBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+productCols+` FROM products WHERE sku=$1`, sku)
	return scanProduct(row)
}

func (r *ProductRepo) List(ctx context.Context) ([]*domain.Product, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+productCols+` FROM products ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProductRepo) Create(ctx context.Context, p *domain.Product) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO products (id, sku, name, category_id, unit_price, stock, version, created_at, updated_at)
		VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,$7,$8,$9)`,
		p.ID, p.SKU, p.Name, p.CategoryID, p.UnitPrice, p.Stock, p.Version, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *ProductRepo) Update(ctx context.Context, p *domain.Product) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE products
		   SET sku=$2, name=$3, category_id=NULLIF($4,''), unit_price=$5, updated_at=$6
		 WHERE id=$1`,
		p.ID, p.SKU, p.Name, p.CategoryID, p.UnitPrice, p.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return port.ErrNotFound
	}
	return nil
}

// DecrementStock subtracts qty IFF the row's version still matches. If
// not, the caller (CreateSale) sees ErrStockConflict and can retry the
// whole request after re-fetching.
func (r *ProductRepo) DecrementStock(ctx context.Context, id string, qty, version int) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE products
		   SET stock=stock-$2, version=version+1, updated_at=NOW()
		 WHERE id=$1 AND version=$3 AND stock >= $2`,
		id, qty, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return port.ErrStockConflict
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(row scanner) (*domain.Product, error) {
	p := &domain.Product{}
	var categoryID *string
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &categoryID, &p.UnitPrice, &p.Stock, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, port.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if categoryID != nil {
		p.CategoryID = *categoryID
	}
	return p, nil
}
