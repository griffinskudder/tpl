package models

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID              uuid.UUID
	Name            string
	Price           int64
	PriceAdditional int64
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}
