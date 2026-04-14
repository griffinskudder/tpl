package models

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID              uuid.UUID
	Subject         *string
	Invitation      *string
	Name            string
	Surname         string
	Email           string
	Phone           string
	BillingAddress  *Address
	ShippingAddress *Address
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}
