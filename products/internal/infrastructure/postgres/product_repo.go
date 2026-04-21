package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"test-unigroup-products/internal/domain"
	"test-unigroup-products/pkg/postgres"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type productRepo struct {
	db *sqlx.DB
}

func NewProductRepo(db *sqlx.DB) domain.ProductRepository {
	return &productRepo{db: db}
}

const (
	createProductSQL   = `INSERT INTO products (id, name, price) VALUES (:id, :name, :price) RETURNING created_at`
	getProductSQL      = `SELECT id, name, price, created_at FROM products WHERE id = $1`
	getProductsListSQL = `SELECT id, name, price, created_at FROM products WHERE id > $1 ORDER BY id ASC LIMIT $2`
	deleteProductSQL   = `DELETE FROM products WHERE id = $1`
)

func (r *productRepo) conn(ctx context.Context) sqlx.ExtContext {
	return postgres.TxFromContext(ctx, r.db)
}

func (r *productRepo) Create(ctx context.Context, product *domain.Product) (retErr error) {
	rows, err := sqlx.NamedQueryContext(ctx, r.conn(ctx), createProductSQL, toProductModel(product))
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	defer func() {
		if closeErr := rows.Close(); closeErr != nil && retErr == nil {
			retErr = fmt.Errorf("create product: %w", closeErr)
		}
	}()

	if rows.Next() {
		if err := rows.Scan(&product.CreatedAt); err != nil {
			return fmt.Errorf("scan created_at: %w", err)
		}
	}
	return nil
}

func (r *productRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var m ProductModel
	err := sqlx.GetContext(ctx, r.conn(ctx), &m, getProductSQL, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return toProductDomain(&m), nil
}

func (r *productRepo) GetList(ctx context.Context, lastID uuid.UUID, limit int) ([]domain.Product, error) {
	var models []ProductModel
	if err := sqlx.SelectContext(ctx, r.conn(ctx), &models, getProductsListSQL, lastID, limit); err != nil {
		return nil, fmt.Errorf("get products list: %w", err)
	}
	result := make([]domain.Product, len(models))
	for i := range models {
		result[i] = *toProductDomain(&models[i])
	}
	return result, nil
}

func (r *productRepo) Delete(ctx context.Context, ID uuid.UUID) error {
	res, err := r.conn(ctx).ExecContext(ctx, deleteProductSQL, ID)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete product rows affected: %w", err)
	}
	if n == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
