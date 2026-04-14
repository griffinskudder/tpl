package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(db *Database) *Repository {
	return &Repository{pool: db.pool}
}
