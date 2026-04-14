package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func scanProduct(s pgx.Row) (*models.Product, error) {
	var (
		id              pgtype.UUID
		name            string
		price           int64
		priceAdditional int64
		createdAt       time.Time
		updatedAt       *time.Time
	)

	if err := s.Scan(
		&id,
		&name,
		&price,
		&priceAdditional,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNoRows
		}

		return nil, err
	}

	return &models.Product{
		ID:              uuid.UUID(id.Bytes),
		Name:            name,
		Price:           price,
		PriceAdditional: priceAdditional,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}, nil
}

func (r *Repository) ListProducts(ctx context.Context) ([]*models.Product, error) {
	var query = `SELECT id, name, price, price_additional, created_at, updated_at FROM products ORDER BY name`

	rows, err := r.pool.Query(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var models []*models.Product

	for rows.Next() {
		model, err := scanProduct(rows)

		if err != nil {
			return nil, err
		}

		models = append(models, model)
	}

	return models, rows.Err()
}

func (r *Repository) CreateProduct(ctx context.Context, model *models.Product) error {
	var query = `INSERT INTO products (id, name, price, price_additional, created_at) VALUES ($1, $2, $3, $4, $5)`

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Name,
		model.Price,
		model.PriceAdditional,
		model.CreatedAt,
	)

	return err
}

func (r *Repository) GetProduct(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	var query = `SELECT id, name, price, price_additional, created_at, updated_at FROM products WHERE id = $1`

	row := r.pool.QueryRow(ctx, query, id)

	return scanProduct(row)
}

func (r *Repository) UpdateProduct(ctx context.Context, model *models.Product) error {
	var query = `
		UPDATE products
		SET name = $2, price = $3, price_additional = $4, updated_at = $5
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Name,
		model.Price,
		model.PriceAdditional,
		model.UpdatedAt,
	)

	return err
}

func (r *Repository) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)

	return err
}
