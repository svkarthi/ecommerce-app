package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"order-service/internal/order/domain"
)

const tracerName = "order-service/service"

type Repository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateOrder(ctx context.Context, req CreateOrderRequest) (*domain.Order, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.CreateOrder")
	defer span.End()

	now := time.Now().UTC()
	order := &domain.Order{
		ID:              uuid.New(),
		CustomerID:      req.CustomerID,
		Status:          domain.StatusCreated,
		ShippingAddress: req.ShippingAddress,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	var total float64
	items := make([]domain.OrderItem, 0, len(req.Items))
	for _, in := range req.Items {
		subtotal := in.Price * float64(in.Quantity)
		total += subtotal
		items = append(items, domain.OrderItem{
			ID:        uuid.New(),
			OrderID:   order.ID,
			ProductID: in.ProductID,
			Name:      in.Name,
			Price:     in.Price,
			Quantity:  in.Quantity,
			Subtotal:  subtotal,
		})
	}
	order.TotalAmount = total
	order.Items = items

	span.SetAttributes(
		attribute.String("order.id", order.ID.String()),
		attribute.String("order.customer_id", order.CustomerID.String()),
		attribute.Float64("order.total_amount", order.TotalAmount),
	)

	if err := s.repo.Create(ctx, order); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("service.CreateOrder: %w", err)
	}
	return order, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.GetByID")
	defer span.End()

	span.SetAttributes(attribute.String("order.id", id.String()))

	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("service.GetByID: %w", err)
	}
	return order, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.UpdateStatus")
	defer span.End()

	span.SetAttributes(
		attribute.String("order.id", id.String()),
		attribute.String("order.status", string(status)),
	)

	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("service.UpdateStatus: %w", err)
	}
	return nil
}
