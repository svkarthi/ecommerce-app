package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"product-service/internal/common"
	"product-service/internal/inventory/domain"
)

const tracerName = "product-service/inventory/repository"

type Repository struct {
	DB *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.GetByProductID")
	defer span.End()
	span.SetAttributes(semconv.DBSystemPostgreSQL, attribute.String("product.id", productID))

	inv := &domain.Inventory{ProductID: productID}
	err := r.DB.QueryRow(ctx, `
		SELECT available_stock, reserved_stock
		FROM inventory
		WHERE product_id = $1
	`, productID).Scan(&inv.AvailableStock, &inv.ReservedStock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrProductNotFound
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return inv, nil
}

func (r *Repository) Reserve(ctx context.Context, tx pgx.Tx, productID string, qty int) error {
	_, span := otel.Tracer(tracerName).Start(ctx, "repository.Reserve")
	defer span.End()
	span.SetAttributes(semconv.DBSystemPostgreSQL, attribute.String("product.id", productID))

	var available, reserved int
	err := tx.QueryRow(ctx, `
		SELECT available_stock, reserved_stock
		FROM inventory
		WHERE product_id = $1
		FOR UPDATE
	`, productID).Scan(&available, &reserved)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	if available-reserved < qty {
		return common.ErrInsufficientStock
	}

	_, err = tx.Exec(ctx, `
		UPDATE inventory
		SET reserved_stock = reserved_stock + $1
		WHERE product_id = $2
	`, qty, productID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}

func (r *Repository) Confirm(ctx context.Context, tx pgx.Tx, productID string, qty int) error {
	_, span := otel.Tracer(tracerName).Start(ctx, "repository.Confirm")
	defer span.End()
	span.SetAttributes(semconv.DBSystemPostgreSQL, attribute.String("product.id", productID))

	_, err := tx.Exec(ctx, `
		UPDATE inventory
		SET available_stock = available_stock - $1,
		    reserved_stock  = reserved_stock  - $1
		WHERE product_id = $2
	`, qty, productID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}

func (r *Repository) Release(ctx context.Context, tx pgx.Tx, productID string, qty int) error {
	_, span := otel.Tracer(tracerName).Start(ctx, "repository.Release")
	defer span.End()
	span.SetAttributes(semconv.DBSystemPostgreSQL, attribute.String("product.id", productID))

	_, err := tx.Exec(ctx, `
		UPDATE inventory
		SET reserved_stock = reserved_stock - $1
		WHERE product_id = $2
	`, qty, productID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}

func (r *Repository) Update(ctx context.Context, productID string, availableStock int) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "repository.Update")
	defer span.End()
	span.SetAttributes(semconv.DBSystemPostgreSQL, attribute.String("product.id", productID))

	tag, err := r.DB.Exec(ctx, `
		UPDATE inventory
		SET available_stock = $1
		WHERE product_id = $2
	`, availableStock, productID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}
	if tag.RowsAffected() == 0 {
		return common.ErrProductNotFound
	}
	return nil
}
