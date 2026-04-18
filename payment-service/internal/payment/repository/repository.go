package repository

import (
	"context"
	"errors"
	"fmt"
	"payment-service/internal/common"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"payment-service/internal/payment/domain"
	"payment-service/internal/payment/service"
)

const tracerName = "payment-service/repository"

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) service.Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, p *domain.Payment) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.Create")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "insert"),
		attribute.String("payment.id", p.ID.String()),
	)

	_, err := r.db.Exec(ctx, `
		INSERT INTO payments (id, order_id, amount, status, created_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, p.ID, p.OrderID, p.Amount, p.Status)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository.Create: %w", err)
	}
	return nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.GetByID")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "select"),
		attribute.String("payment.id", id.String()),
	)

	p := &domain.Payment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, order_id, amount, status, created_at
		FROM payments
		WHERE id = $1
	`, id).Scan(&p.ID, &p.OrderID, &p.Amount, &p.Status, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrPaymentNotFound
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByID: %w", err)
	}
	return p, nil
}

func (r *repository) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.GetByOrderID")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "select"),
		attribute.String("payment.order_id", orderID.String()),
	)

	p := &domain.Payment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, order_id, amount, status, created_at
		FROM payments
		WHERE order_id = $1
	`, orderID).Scan(&p.ID, &p.OrderID, &p.Amount, &p.Status, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrPaymentNotFound
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByOrderID: %w", err)
	}
	return p, nil
}
