package service

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"product-service/internal/inventory/domain"
)

type Repository interface {
	GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error)
	Reserve(tx pgx.Tx, productID string, qty int) error
	Confirm(tx pgx.Tx, productID string, qty int) error
	Release(tx pgx.Tx, productID string, qty int) error
	Update(ctx context.Context, productID string, availableStock int) error
}

type Service struct {
	db   *pgxpool.Pool
	repo Repository
}

func NewService(db *pgxpool.Pool, repo Repository) *Service {
	return &Service{db: db, repo: repo}
}

func (s *Service) GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error) {
	return s.repo.GetByProductID(ctx, productID)
}

func (s *Service) Reserve(req ReserveRequest) error {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Reserve(tx, item.ProductID, item.Quantity); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// Confirm reduces available_stock and reserved_stock after a successful order.
func (s *Service) Confirm(req ReserveRequest) error {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Confirm(tx, item.ProductID, item.Quantity); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Service) Update(productID string, req UpdateRequest) error {
	return s.repo.Update(context.Background(), productID, req.AvailableStock)
}

// Release decrements reserved_stock when an order fails or is cancelled.
func (s *Service) Release(req ReserveRequest) error {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Release(tx, item.ProductID, item.Quantity); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
