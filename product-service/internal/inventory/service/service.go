package service

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"product-service/internal/inventory/domain"
)

const tracerName = "product-service/inventory/service"

type Repository interface {
	GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error)
	Reserve(ctx context.Context, tx pgx.Tx, productID string, qty int) error
	Confirm(ctx context.Context, tx pgx.Tx, productID string, qty int) error
	Release(ctx context.Context, tx pgx.Tx, productID string, qty int) error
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
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.GetByProductID")
	defer span.End()
	span.SetAttributes(attribute.String("product.id", productID))

	inv, err := s.repo.GetByProductID(ctx, productID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return inv, err
}

func (s *Service) Reserve(ctx context.Context, req ReserveRequest) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.Reserve")
	defer span.End()
	span.SetAttributes(attribute.String("order.id", req.OrderID))

	tx, err := s.db.Begin(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Reserve(ctx, tx, item.ProductID, item.Quantity); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) Confirm(ctx context.Context, req ReserveRequest) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.Confirm")
	defer span.End()
	span.SetAttributes(attribute.String("order.id", req.OrderID))

	tx, err := s.db.Begin(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Confirm(ctx, tx, item.ProductID, item.Quantity); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) Release(ctx context.Context, req ReserveRequest) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.Release")
	defer span.End()
	span.SetAttributes(attribute.String("order.id", req.OrderID))

	tx, err := s.db.Begin(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range req.Items {
		if err := s.repo.Release(ctx, tx, item.ProductID, item.Quantity); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) Update(ctx context.Context, productID string, req UpdateRequest) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "service.Update")
	defer span.End()
	span.SetAttributes(attribute.String("product.id", productID))

	if err := s.repo.Update(ctx, productID, req.AvailableStock); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}
	return nil
}
