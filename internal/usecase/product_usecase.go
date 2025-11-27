package usecase

import (
	"context"
	"github.com/go-playground/validator/v10"
	"mini_project/internal/domain"
	"mini_project/internal/repository"
	"time"
)

type ProductUsecase struct {
	repo     repository.ProductRepository
	validate *validator.Validate
}

func NewProductUsecase(repo repository.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		repo:     repo,
		validate: validator.New(),
	}
}

func (u *ProductUsecase) Create(ctx context.Context, p *domain.Product) error {
	// validate domain model via DTO usually, but validate here for safety
	if err := u.validate.Struct(p); err != nil {
		return ErrInvalidArg
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	return u.repo.Create(ctx, p)
}

func (u *ProductUsecase) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	p, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrProductNotFound
	}
	return p, nil
}

func (u *ProductUsecase) GetAll(ctx context.Context, limit, offset int) ([]*domain.Product, error) {
	return u.repo.GetAll(ctx, limit, offset)
}

func (u *ProductUsecase) Update(ctx context.Context, p *domain.Product) error {
	// check exists
	_, err := u.repo.GetByID(ctx, p.ID)
	if err != nil {
		return ErrProductNotFound
	}
	p.UpdatedAt = time.Now().UTC()
	return u.repo.Update(ctx, p)
}

func (u *ProductUsecase) Delete(ctx context.Context, id int64) error {
	// check exists
	_, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return ErrProductNotFound
	}
	return u.repo.Delete(ctx, id)
}
