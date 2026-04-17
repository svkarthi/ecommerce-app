package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"product-service/internal/common"
	"product-service/internal/product/domain"
)

type Repository interface {
	Create(ctx context.Context, p *domain.Product, initialStock int) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, filter Filter) ([]*domain.Product, int, error)
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.Product, error) {
	p := &domain.Product{
		ID:    uuid.New(),
		Name:  input.Name,
		Price: input.Price,
	}
	if err := s.repo.Create(ctx, p, input.InitialStock); err != nil {
		return nil, fmt.Errorf("Service.Create: %w", err)
	}
	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Service.GetByID: %w", err)
	}
	return p, nil
}

func (s *Service) List(ctx context.Context, filter Filter) ([]*domain.Product, int, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	products, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("Service.List: %w", err)
	}
	return products, total, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Service.Update: %w", err)
	}
	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Price != nil {
		if *input.Price <= 0 {
			return nil, common.ErrInvalidPrice
		}
		p.Price = *input.Price
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("Service.Update: %w", err)
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("Service.Delete: %w", err)
	}
	return nil
}
