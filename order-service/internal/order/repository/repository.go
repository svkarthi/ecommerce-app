package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"order-service/internal/order/domain"
	"order-service/internal/order/service"
)

const tracerName = "order-service/repository"

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) service.Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, o *domain.Order) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.Create")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "insert"),
		attribute.String("order.id", o.ID.String()),
	)

	tx, err := r.db.Begin(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository.Create: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	addrJSON, err := json.Marshal(o.ShippingAddress)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository.Create: marshal address: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO orders (id, user_id, total_amount, status, shipping_address, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
	`, o.ID, o.CustomerID, o.TotalAmount, o.Status, addrJSON, o.CreatedAt)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository.Create: insert order: %w", err)
	}

	for _, item := range o.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (id, order_id, product_id, name, price, quantity, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, item.ID, item.OrderID, item.ProductID, item.Name, item.Price, item.Quantity, item.Subtotal)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return fmt.Errorf("repository.Create: insert item: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.GetByID")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "select"),
		attribute.String("order.id", id.String()),
	)

	o := &domain.Order{}
	var addrJSON []byte

	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, total_amount, status, shipping_address, created_at, updated_at
		FROM orders
		WHERE id = $1
	`, id).Scan(&o.ID, &o.CustomerID, &o.TotalAmount, &o.Status, &addrJSON, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrOrderNotFound
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByID: %w", err)
	}

	if err := json.Unmarshal(addrJSON, &o.ShippingAddress); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByID: unmarshal address: %w", err)
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, product_id, name, price, quantity, subtotal
		FROM order_items
		WHERE order_id = $1
		ORDER BY id
	`, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByID: query items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Name,
			&item.Price, &item.Quantity, &item.Subtotal); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, fmt.Errorf("repository.GetByID: scan item: %w", err)
		}
		o.Items = append(o.Items, item)
	}
	if err := rows.Err(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repository.GetByID: rows error: %w", err)
	}

	return o, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.UpdateStatus")
	defer span.End()
	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		attribute.String("db.operation", "update"),
		attribute.String("order.id", id.String()),
		attribute.String("order.status", string(status)),
	)

	result, err := r.db.Exec(ctx, `
		UPDATE orders SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return fmt.Errorf("repository.UpdateStatus: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}
