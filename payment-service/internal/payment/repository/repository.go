package repository

import (
	"context"
	"errors"
	"fmt"
	"payment-service/internal/common"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"payment-service/internal/payment/domain"
	"payment-service/internal/payment/service"
)

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) service.Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, p *domain.Payment) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO payments (id, order_id, amount, status, created_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, p.ID, p.OrderID, p.Amount, p.Status)
	if err != nil {
		return fmt.Errorf("repository.Create: %w", err)
	}
	return nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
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
		return nil, fmt.Errorf("repository.GetByID: %w", err)
	}
	return p, nil
}

func (r *repository) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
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
		return nil, fmt.Errorf("repository.GetByOrderID: %w", err)
	}
	return p, nil
}
