package repository

import (
	"context"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrNoRows = pgx.ErrNoRows

type CustomerFilters struct {
	Subject *string
}

type ProductVariantFilters struct {
	ProductID *uuid.UUID
}

type ReservationFilters struct {
	CustomerID *uuid.UUID
	Status     *models.ReservationStatus
}

type AccessKeys interface {
	CreateAccessKey(ctx context.Context, model *models.AccessKey) error
	DeleteAccessKey(ctx context.Context, name string) error
	GetAccessKeyByHash(ctx context.Context, hash string) (*models.AccessKey, error)
	GetAccessKeyByName(ctx context.Context, name string) (*models.AccessKey, error)
}

type Customers interface {
	CreateCustomer(ctx context.Context, model *models.Customer) error
	DeleteCustomer(ctx context.Context, customerID uuid.UUID) error
	GetCustomer(ctx context.Context, customerID uuid.UUID) (*models.Customer, error)
	GetCustomerBySubject(ctx context.Context, subject string) (*models.Customer, error)
	QueryCustomers(ctx context.Context, filters *CustomerFilters) ([]*models.Customer, error)
	UpdateCustomer(ctx context.Context, model *models.Customer) error
}

type Products interface {
	CreateProduct(ctx context.Context, model *models.Product) error
	DeleteProduct(ctx context.Context, productID uuid.UUID) error
	GetProduct(ctx context.Context, productID uuid.UUID) (*models.Product, error)
	ListProducts(ctx context.Context) ([]*models.Product, error)
	UpdateProduct(ctx context.Context, model *models.Product) error
}

type ProductVariants interface {
	CreateProductVariant(ctx context.Context, model *models.ProductVariant) error
	DeleteProductVariant(ctx context.Context, variantID uuid.UUID) error
	GetProductVariant(ctx context.Context, variantID uuid.UUID) (*models.ProductVariant, error)
	QueryProductVariants(ctx context.Context, filters *ProductVariantFilters) ([]*models.ProductVariant, error)
	UpdateProductVariant(ctx context.Context, model *models.ProductVariant) error
}

type Reservations interface {
	CreateReservation(ctx context.Context, model *models.Reservation) error
	DeleteReservation(ctx context.Context, reservationID uuid.UUID) error
	GetReservation(ctx context.Context, reservationID uuid.UUID) (*models.Reservation, error)
	QueryReservations(ctx context.Context, filters *ReservationFilters) ([]*models.Reservation, error)
	UpdateReservation(ctx context.Context, model *models.Reservation) error
}

type Repository interface {
	AccessKeys
	Customers
	Products
	ProductVariants
	Reservations
}
