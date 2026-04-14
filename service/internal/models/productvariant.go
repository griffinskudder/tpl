package models

import (
	"time"

	"github.com/google/uuid"
)

type ProductVariant struct {
	ID        uuid.UUID
	Name      string
	ProductID uuid.UUID
	CreatedAt time.Time
	UpdatedAt *time.Time
}
