package service

import (
	"context"
	"fmt"
	"payment-service/internal/common"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"payment-service/internal/payment/domain"
)

const tracerName = "payment-service/service"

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

func (s *Service) Process(ctx context.Context, req ProcessRequest) (*domain.Payment, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.Process")
	defer span.End()

	if req.Amount <= 0 {
		return nil, common.ErrInvalidAmount
	}

	p := &domain.Payment{
		ID:      uuid.New(),
		OrderID: req.OrderID,
		Amount:  req.Amount,
		Status:  domain.StatusSuccess,
	}

	span.SetAttributes(
		attribute.String("payment.id", p.ID.String()),
		attribute.String("payment.order_id", p.OrderID.String()),
		attribute.Float64("payment.amount", p.Amount),
	)

	if err := s.repo.Create(ctx, p); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("Service.Process: %w", err)
	}
	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.GetByID")
	defer span.End()

	span.SetAttributes(attribute.String("payment.id", id.String()))

	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("Service.GetByID: %w", err)
	}
	return p, nil
}

func (s *Service) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.GetByOrderID")
	defer span.End()

	span.SetAttributes(attribute.String("payment.order_id", orderID.String()))

	p, err := s.repo.GetByOrderID(ctx, orderID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("Service.GetByOrderID: %w", err)
	}
	return p, nil
}
