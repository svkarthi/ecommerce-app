package service

import (
	"context"
	"fmt"
	"payment-service/internal/common"

	"github.com/google/uuid"

	"payment-service/internal/payment/domain"
)

type Repository interface {
	Create(ctx context.Context, p *domain.Payment) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error)
	GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Process creates and persists a payment record. The caller is responsible for
// publishing payment.success or payment.failed based on the returned error.
func (s *Service) Process(ctx context.Context, req ProcessRequest) (*domain.Payment, error) {
	if req.Amount <= 0 {
		return nil, common.ErrInvalidAmount
	}

	p := &domain.Payment{
		ID:      uuid.New(),
		OrderID: req.OrderID,
		Amount:  req.Amount,
		Status:  domain.StatusSuccess,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("Service.Process: %w", err)
	}

	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Service.GetByID: %w", err)
	}
	return p, nil
}

func (s *Service) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	p, err := s.repo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("Service.GetByOrderID: %w", err)
	}
	return p, nil
}
