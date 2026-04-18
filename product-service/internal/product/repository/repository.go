package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"product-service/internal/common"
	"product-service/internal/product/domain"
	"product-service/internal/product/service"
)

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) service.Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, p *domain.Product, initialStock int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO products (id, name, price) VALUES ($1, $2, $3)`,
		p.ID, p.Name, p.Price)
	if err != nil {
		return fmt.Errorf("repository.Create: insert product: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO inventory (product_id, available_stock, reserved_stock) VALUES ($1, $2, 0)`,
		p.ID, initialStock)
	if err != nil {
		return fmt.Errorf("repository.Create: insert inventory: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p := &domain.Product{}
	err := r.db.QueryRow(ctx,
		`SELECT id, name, price FROM products WHERE id = $1`, id).
		Scan(&p.ID, &p.Name, &p.Price)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, common.ErrProductNotFound
		}
		return nil, fmt.Errorf("repository.GetByID: %w", err)
	}
	return p, nil
}

func (r *repository) List(ctx context.Context, f service.Filter) ([]*domain.Product, int, error) {
	where := "WHERE 1=1"
	args := []any{}
	argIdx := 1

	if f.MinPrice > 0 {
		where += fmt.Sprintf(" AND price >= $%d", argIdx)
		args = append(args, f.MinPrice)
		argIdx++
	}
	if f.MaxPrice > 0 {
		where += fmt.Sprintf(" AND price <= $%d", argIdx)
		args = append(args, f.MaxPrice)
		argIdx++
	}

	var total int
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM products %s", where), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository.List count: %w", err)
	}

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, name, price FROM products %s
		ORDER BY id LIMIT $%d OFFSET $%d`, where, argIdx, argIdx+1),
		append(args, f.PageSize, (f.Page-1)*f.PageSize)...)
	if err != nil {
		return nil, 0, fmt.Errorf("repository.List query: %w", err)
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		p := &domain.Product{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			return nil, 0, fmt.Errorf("repository.List scan: %w", err)
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *repository) Update(ctx context.Context, p *domain.Product) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE products SET name = $1, price = $2 WHERE id = $3`,
		p.Name, p.Price, p.ID)
	if err != nil {
		return fmt.Errorf("repository.Update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return common.ErrProductNotFound
	}
	return nil
}

func (r *repository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return common.ErrProductNotFound
	}
	return nil
}
