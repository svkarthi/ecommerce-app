package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"product-service/internal/common"
	"product-service/internal/inventory/domain"
)

type Repository struct {
	DB *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error) {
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
		return nil, err
	}
	return inv, nil
}

func (r *Repository) Reserve(tx pgx.Tx, productID string, qty int) error {
	var available, reserved int

	err := tx.QueryRow(context.Background(), `
		SELECT available_stock, reserved_stock
		FROM inventory
		WHERE product_id = $1
		FOR UPDATE
	`, productID).Scan(&available, &reserved)
	if err != nil {
		return err
	}

	if available-reserved < qty {
		return common.ErrInsufficientStock
	}

	_, err = tx.Exec(context.Background(), `
		UPDATE inventory
		SET reserved_stock = reserved_stock + $1
		WHERE product_id = $2
	`, qty, productID)

	return err
}

func (r *Repository) Update(ctx context.Context, productID string, availableStock int) error {
	tag, err := r.DB.Exec(ctx, `
		UPDATE inventory
		SET available_stock = $1
		WHERE product_id = $2
	`, availableStock, productID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return common.ErrProductNotFound
	}
	return nil
}

// Confirm reduces available_stock and reserved_stock after a successful order.
func (r *Repository) Confirm(tx pgx.Tx, productID string, qty int) error {
	_, err := tx.Exec(context.Background(), `
		UPDATE inventory
		SET available_stock = available_stock - $1,
		    reserved_stock  = reserved_stock  - $1
		WHERE product_id = $2
	`, qty, productID)
	return err
}

// Release decrements reserved_stock when an order fails or is cancelled.
func (r *Repository) Release(tx pgx.Tx, productID string, qty int) error {
	_, err := tx.Exec(context.Background(), `
		UPDATE inventory
		SET reserved_stock = reserved_stock - $1
		WHERE product_id = $2
	`, qty, productID)
	return err
}
