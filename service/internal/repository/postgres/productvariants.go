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

func scanProductVariant(s pgx.Row) (*models.ProductVariant, error) {
	var (
		id        pgtype.UUID
		name      string
		productID pgtype.UUID
		createdAt time.Time
		updatedAt *time.Time
	)

	if err := s.Scan(
		&id,
		&name,
		&productID,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNoRows
		}

		return nil, err
	}

	return &models.ProductVariant{
		ID:        uuid.UUID(id.Bytes),
		Name:      name,
		ProductID: uuid.UUID(productID.Bytes),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (r *Repository) QueryProductVariants(ctx context.Context, filters *repository.ProductVariantFilters) ([]*models.ProductVariant, error) {
	var (
		query = `SELECT id, name, product_id, created_at, updated_at FROM product_variants`
		args  []any
	)

	if filters != nil && filters.ProductID != nil {
		query += ` WHERE product_id = $1`
		args = append(args, filters.ProductID)
	}

	query += ` ORDER BY name`

	rows, err := r.pool.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var models []*models.ProductVariant

	for rows.Next() {
		v, err := scanProductVariant(rows)

		if err != nil {
			return nil, err
		}

		models = append(models, v)
	}

	return models, rows.Err()
}

func (r *Repository) CreateProductVariant(ctx context.Context, model *models.ProductVariant) error {
	var query = `INSERT INTO product_variants (id, name, product_id, created_at) VALUES ($1, $2, $3, $4)`

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Name,
		model.ProductID,
		model.CreatedAt,
	)

	return err
}

func (r *Repository) GetProductVariant(ctx context.Context, id uuid.UUID) (*models.ProductVariant, error) {
	var query = `SELECT id, name, product_id, created_at, updated_at FROM product_variants WHERE id = $1`

	row := r.pool.QueryRow(ctx, query, id)

	return scanProductVariant(row)
}

func (r *Repository) UpdateProductVariant(ctx context.Context, model *models.ProductVariant) error {
	var query = `
		UPDATE product_variants SET name = $2, product_id = $3, updated_at = $4 WHERE id = $1`

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Name,
		model.ProductID,
		model.UpdatedAt,
	)

	return err
}

func (r *Repository) DeleteProductVariant(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM product_variants WHERE id = $1`, id)

	return err
}
