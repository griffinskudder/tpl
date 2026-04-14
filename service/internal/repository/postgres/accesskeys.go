package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateAccessKey(ctx context.Context, model *models.AccessKey) error {
	var query = `INSERT INTO access_keys (name, key_hash, created_at) VALUES ($1, $2, $3)`

	_, err := r.pool.Exec(ctx, query,
		model.Name,
		model.KeyHash,
		model.CreatedAt,
	)

	return err
}

func (r *Repository) GetAccessKeyByName(ctx context.Context, name string) (*models.AccessKey, error) {
	var query = `SELECT name, key_hash, created_at FROM access_keys WHERE name = $1`

	row := r.pool.QueryRow(ctx, query, name)

	return scanAccessKey(row)
}

func (r *Repository) GetAccessKeyByHash(ctx context.Context, hash string) (*models.AccessKey, error) {
	var query = `SELECT name, key_hash, created_at FROM access_keys WHERE key_hash = $1`

	row := r.pool.QueryRow(ctx, query, hash)

	return scanAccessKey(row)
}

func (r *Repository) DeleteAccessKey(ctx context.Context, name string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM access_keys WHERE name = $1`, name)

	return err
}

func scanAccessKey(s pgx.Row) (*models.AccessKey, error) {
	var (
		name      string
		keyHash   string
		createdAt time.Time
	)

	if err := s.Scan(&name, &keyHash, &createdAt); err != nil {
		if errors.Is(err, repository.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &models.AccessKey{
		Name:      name,
		KeyHash:   keyHash,
		CreatedAt: createdAt,
	}, nil
}
