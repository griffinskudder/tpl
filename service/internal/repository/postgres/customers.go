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

func scanCustomer(s pgx.Row) (*models.Customer, error) {
	var (
		id                 pgtype.UUID
		subject            *string
		invitation         *string
		name               string
		surname            string
		email              string
		phone              string
		billingLine1       *string
		billingLine2       *string
		billingCity        *string
		billingState       *string
		billingPostalCode  *string
		billingCountry     *string
		shippingLine1      *string
		shippingLine2      *string
		shippingCity       *string
		shippingState      *string
		shippingPostalCode *string
		shippingCountry    *string
		createdAt          time.Time
		updatedAt          *time.Time
	)

	if err := s.Scan(
		&id,
		&subject,
		&invitation,
		&name,
		&surname,
		&email,
		&phone,
		&billingLine1,
		&billingLine2,
		&billingCity,
		&billingState,
		&billingPostalCode,
		&billingCountry,
		&shippingLine1,
		&shippingLine2,
		&shippingCity,
		&shippingState,
		&shippingPostalCode,
		&shippingCountry,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNoRows
		}

		return nil, err
	}

	customer := &models.Customer{
		ID:         uuid.UUID(id.Bytes),
		Subject:    subject,
		Invitation: invitation,
		Name:       name,
		Surname:    surname,
		Email:      email,
		Phone:      phone,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}

	if billingLine1 != nil {
		customer.BillingAddress = &models.Address{
			Line1:      *billingLine1,
			Line2:      billingLine2,
			City:       *billingCity,
			State:      *billingState,
			PostalCode: *billingPostalCode,
			Country:    *billingCountry,
		}
	}

	if shippingLine1 != nil {
		customer.ShippingAddress = &models.Address{
			Line1:      *shippingLine1,
			Line2:      shippingLine2,
			City:       *shippingCity,
			State:      *shippingState,
			PostalCode: *shippingPostalCode,
			Country:    *shippingCountry,
		}
	}

	return customer, nil
}

func (r *Repository) QueryCustomers(ctx context.Context, filters *repository.CustomerFilters) ([]*models.Customer, error) {
	var (
		query = `
			SELECT
				id,
				subject,
				invitation,
				name,
				surname,
				email,
				phone,
				billing_address_line1,
				billing_address_line2,
				billing_address_city,
				billing_address_state,
				billing_address_postal_code,
				billing_address_country,
				shipping_address_line1,
				shipping_address_line2,
				shipping_address_city,
				shipping_address_state,
				shipping_address_postal_code,
				shipping_address_country,
				created_at,
				updated_at
			FROM customers`
		args []any
	)

	if filters != nil && filters.Subject != nil {
		query += ` WHERE subject = $1`
		args = append(args, filters.Subject)
	}

	query += ` ORDER BY surname, name`

	rows, err := r.pool.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var customers []*models.Customer

	for rows.Next() {
		customer, err := scanCustomer(rows)

		if err != nil {
			return nil, err
		}

		customers = append(customers, customer)
	}

	return customers, rows.Err()
}

func (r *Repository) CreateCustomer(ctx context.Context, model *models.Customer) error {
	var query = `
		INSERT INTO customers (
			id,
			subject,
			invitation,
			name,
			surname,
			email,
			phone,
			billing_address_line1,
			billing_address_line2,
			billing_address_city,
			billing_address_state,
			billing_address_postal_code,
			billing_address_country,
			shipping_address_line1,
			shipping_address_line2,
			shipping_address_city,
			shipping_address_state,
			shipping_address_postal_code,
			shipping_address_country,
			created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18, $19,
			$20
		)`

	var (
		billingLine1, billingLine2, billingCity, billingState, billingPostalCode, billingCountry       *string
		shippingLine1, shippingLine2, shippingCity, shippingState, shippingPostalCode, shippingCountry *string
	)

	if model.BillingAddress != nil {
		billingLine1 = &model.BillingAddress.Line1
		billingLine2 = model.BillingAddress.Line2
		billingCity = &model.BillingAddress.City
		billingState = &model.BillingAddress.State
		billingPostalCode = &model.BillingAddress.PostalCode
		billingCountry = &model.BillingAddress.Country
	}

	if model.ShippingAddress != nil {
		shippingLine1 = &model.ShippingAddress.Line1
		shippingLine2 = model.ShippingAddress.Line2
		shippingCity = &model.ShippingAddress.City
		shippingState = &model.ShippingAddress.State
		shippingPostalCode = &model.ShippingAddress.PostalCode
		shippingCountry = &model.ShippingAddress.Country
	}

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Subject,
		model.Invitation,
		model.Name,
		model.Surname,
		model.Email,
		model.Phone,
		billingLine1, billingLine2, billingCity, billingState, billingPostalCode, billingCountry,
		shippingLine1, shippingLine2, shippingCity, shippingState, shippingPostalCode, shippingCountry,
		model.CreatedAt,
	)

	return err
}

func (r *Repository) GetCustomer(ctx context.Context, customerID uuid.UUID) (*models.Customer, error) {
	query := `
		SELECT
			id,
			subject,
			invitation,
			name,
			surname,
			email,
			phone,
			billing_address_line1,
			billing_address_line2,
			billing_address_city,
			billing_address_state,
			billing_address_postal_code,
			billing_address_country,
			shipping_address_line1,
			shipping_address_line2,
			shipping_address_city,
			shipping_address_state,
			shipping_address_postal_code,
			shipping_address_country,
			created_at,
			updated_at
		FROM customers
		WHERE id = $1`

	return r.queryCustomer(ctx, query, customerID)
}

func (r *Repository) GetCustomerBySubject(ctx context.Context, subject string) (*models.Customer, error) {
	query := `
		SELECT
			id,
			subject,
			invitation,
			name,
			surname,
			email,
			phone,
			billing_address_line1,
			billing_address_line2,
			billing_address_city,
			billing_address_state,
			billing_address_postal_code,
			billing_address_country,
			shipping_address_line1,
			shipping_address_line2,
			shipping_address_city,
			shipping_address_state,
			shipping_address_postal_code,
			shipping_address_country,
			created_at,
			updated_at
		FROM customers
		WHERE subject = $1`

	return r.queryCustomer(ctx, query, subject)
}

func (r *Repository) UpdateCustomer(ctx context.Context, model *models.Customer) error {
	var query = `
		UPDATE customers SET
			subject                     = $2,
			invitation                  = $3,
			name                        = $4,
			surname                     = $5,
			email                       = $6,
			phone                       = $7,
			billing_address_line1       = $8,
			billing_address_line2       = $9,
			billing_address_city        = $10,
			billing_address_state       = $11,
			billing_address_postal_code = $12,
			billing_address_country     = $13,
			shipping_address_line1      = $14,
			shipping_address_line2      = $15,
			shipping_address_city       = $16,
			shipping_address_state      = $17,
			shipping_address_postal_code = $18,
			shipping_address_country    = $19,
			updated_at                  = $20
		WHERE id = $1`

	var (
		billingLine1, billingLine2, billingCity, billingState, billingPostalCode, billingCountry       *string
		shippingLine1, shippingLine2, shippingCity, shippingState, shippingPostalCode, shippingCountry *string
	)

	if model.BillingAddress != nil {
		billingLine1 = &model.BillingAddress.Line1
		billingLine2 = model.BillingAddress.Line2
		billingCity = &model.BillingAddress.City
		billingState = &model.BillingAddress.State
		billingPostalCode = &model.BillingAddress.PostalCode
		billingCountry = &model.BillingAddress.Country
	}

	if model.ShippingAddress != nil {
		shippingLine1 = &model.ShippingAddress.Line1
		shippingLine2 = model.ShippingAddress.Line2
		shippingCity = &model.ShippingAddress.City
		shippingState = &model.ShippingAddress.State
		shippingPostalCode = &model.ShippingAddress.PostalCode
		shippingCountry = &model.ShippingAddress.Country
	}

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.Subject,
		model.Invitation,
		model.Name,
		model.Surname,
		model.Email,
		model.Phone,
		billingLine1, billingLine2, billingCity, billingState, billingPostalCode, billingCountry,
		shippingLine1, shippingLine2, shippingCity, shippingState, shippingPostalCode, shippingCountry,
		model.UpdatedAt,
	)

	return err
}

func (r *Repository) queryCustomer(ctx context.Context, query string, value any) (*models.Customer, error) {
	row := r.pool.QueryRow(ctx, query, value)

	return scanCustomer(row)
}

func (r *Repository) DeleteCustomer(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customers WHERE id = $1`, id)

	return err
}
