package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/liliksetyawan/kasir/internal/app/port"
	"github.com/liliksetyawan/kasir/internal/domain"
)

// ProductUseCase exposes catalog operations. Cashier reads, manager writes.
type ProductUseCase struct {
	Repo port.ProductRepo
}

func (u *ProductUseCase) List(ctx context.Context) ([]*domain.Product, error) {
	return u.Repo.List(ctx)
}

func (u *ProductUseCase) Get(ctx context.Context, id string) (*domain.Product, error) {
	return u.Repo.Get(ctx, id)
}

func (u *ProductUseCase) Create(ctx context.Context, p *domain.Product) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	if p.Version == 0 {
		p.Version = 1
	}
	return u.Repo.Create(ctx, p)
}

func (u *ProductUseCase) Update(ctx context.Context, p *domain.Product) error {
	p.UpdatedAt = time.Now().UTC()
	return u.Repo.Update(ctx, p)
}
