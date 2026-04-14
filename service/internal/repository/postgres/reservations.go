package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func scanReservation(s pgx.Row) (*models.Reservation, error) {
	var (
		id                         pgtype.UUID
		customerID                 pgtype.UUID
		status                     string
		hireStartDate              time.Time
		hireEndDate                time.Time
		notes                      *string
		deliveryLine1              *string
		deliveryLine2              *string
		deliveryCity               *string
		deliveryState              *string
		deliveryPostalCode         *string
		deliveryCountry            *string
		productVariantID           pgtype.UUID
		allocationStatus           string
		productNameSnapshot        *string
		productVariantNameSnapshot *string
		price                      int64
		priceAdditional            int64
		total                      int64
		outboundTrackingReference  *string
		returnTrackingReference    *string
		dispatchedAt               *time.Time
		deliveredAt                *time.Time
		returnDispatchedAt         *time.Time
		returnedAt                 *time.Time
		createdAt                  time.Time
		updatedAt                  *time.Time
	)

	if err := s.Scan(
		&id,
		&customerID,
		&status,
		&hireStartDate,
		&hireEndDate,
		&notes,
		&deliveryLine1,
		&deliveryLine2,
		&deliveryCity,
		&deliveryState,
		&deliveryPostalCode,
		&deliveryCountry,
		&productVariantID,
		&allocationStatus,
		&productNameSnapshot,
		&productVariantNameSnapshot,
		&price,
		&priceAdditional,
		&total,
		&outboundTrackingReference,
		&returnTrackingReference,
		&dispatchedAt,
		&deliveredAt,
		&returnDispatchedAt,
		&returnedAt,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNoRows
		}

		return nil, err
	}

	reservation := &models.Reservation{
		ID:                         uuid.UUID(id.Bytes),
		CustomerID:                 uuid.UUID(customerID.Bytes),
		Status:                     models.ReservationStatus(status),
		HireStartDate:              hireStartDate,
		HireEndDate:                hireEndDate,
		Notes:                      notes,
		AllocationStatus:           models.AllocationStatus(allocationStatus),
		ProductNameSnapshot:        productNameSnapshot,
		ProductVariantNameSnapshot: productVariantNameSnapshot,
		Price:                      price,
		PriceAdditional:            priceAdditional,
		Total:                      total,
		OutboundTrackingReference:  outboundTrackingReference,
		ReturnTrackingReference:    returnTrackingReference,
		DispatchedAt:               dispatchedAt,
		DeliveredAt:                deliveredAt,
		ReturnDispatchedAt:         returnDispatchedAt,
		ReturnedAt:                 returnedAt,
		CreatedAt:                  createdAt,
		UpdatedAt:                  updatedAt,
	}

	if productVariantID.Valid {
		v := uuid.UUID(productVariantID.Bytes)
		reservation.ProductVariantID = &v
	}

	if deliveryLine1 != nil {
		reservation.DeliveryAddress = &models.Address{
			Line1:      *deliveryLine1,
			Line2:      deliveryLine2,
			City:       *deliveryCity,
			State:      *deliveryState,
			PostalCode: *deliveryPostalCode,
			Country:    *deliveryCountry,
		}
	}

	return reservation, nil
}

func (r *Repository) QueryReservations(ctx context.Context, filters *repository.ReservationFilters) ([]*models.Reservation, error) {
	var (
		query = `
			SELECT
				id,
				customer_id,
				status,
				hire_start_date,
				hire_end_date,
				notes,
				delivery_address_line1,
				delivery_address_line2,
				delivery_address_city,
				delivery_address_state,
				delivery_address_postal_code,
				delivery_address_country,
				product_variant_id,
				allocation_status,
				product_name_snapshot,
				product_variant_name_snapshot,
				price,
				price_additional,
				total,
				outbound_tracking_reference,
				return_tracking_reference,
				dispatched_at,
				delivered_at,
				return_dispatched_at,
				returned_at,
				created_at,
				updated_at
			FROM reservations`
		conditions []string
		args       []any
	)

	if filters != nil {
		if filters.CustomerID != nil {
			args = append(args, filters.CustomerID)
			conditions = append(conditions, fmt.Sprintf("customer_id = $%d", len(args)))
		}

		if filters.Status != nil {
			args = append(args, filters.Status)
			conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
		}
	}

	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, ` AND `)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var reservations []*models.Reservation

	for rows.Next() {
		reservation, err := scanReservation(rows)

		if err != nil {
			return nil, err
		}

		reservations = append(reservations, reservation)
	}

	return reservations, rows.Err()
}

func (r *Repository) GetReservation(ctx context.Context, reservationID uuid.UUID) (*models.Reservation, error) {
	query := `
		SELECT
			id,
			customer_id,
			status,
			hire_start_date,
			hire_end_date,
			notes,
			delivery_address_line1,
			delivery_address_line2,
			delivery_address_city,
			delivery_address_state,
			delivery_address_postal_code,
			delivery_address_country,
			product_variant_id,
			allocation_status,
			product_name_snapshot,
			product_variant_name_snapshot,
			price,
			price_additional,
			total,
			outbound_tracking_reference,
			return_tracking_reference,
			dispatched_at,
			delivered_at,
			return_dispatched_at,
			returned_at,
			created_at,
			updated_at
		FROM reservations
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, query, reservationID)

	return scanReservation(row)
}

func (r *Repository) CreateReservation(ctx context.Context, model *models.Reservation) error {
	var query = `
		INSERT INTO reservations (
			id,
			customer_id,
			status,
			hire_start_date,
			hire_end_date,
			notes,
			delivery_address_line1,
			delivery_address_line2,
			delivery_address_city,
			delivery_address_state,
			delivery_address_postal_code,
			delivery_address_country,
			product_variant_id,
			allocation_status,
			product_name_snapshot,
			product_variant_name_snapshot,
			price,
			price_additional,
			total,
			outbound_tracking_reference,
			return_tracking_reference,
			dispatched_at,
			delivered_at,
			return_dispatched_at,
			returned_at,
			created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17,
			$18, $19, $20,
			$21, $22, $23, $24, $25, $26
		)`

	var (
		deliveryLine1,
		deliveryLine2,
		deliveryCity,
		deliveryState,
		deliveryPostalCode,
		deliveryCountry *string
	)

	if model.DeliveryAddress != nil {
		deliveryLine1 = &model.DeliveryAddress.Line1
		deliveryLine2 = model.DeliveryAddress.Line2
		deliveryCity = &model.DeliveryAddress.City
		deliveryState = &model.DeliveryAddress.State
		deliveryPostalCode = &model.DeliveryAddress.PostalCode
		deliveryCountry = &model.DeliveryAddress.Country
	}

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.CustomerID,
		model.Status,
		model.HireStartDate,
		model.HireEndDate,
		model.Notes,
		deliveryLine1,
		deliveryLine2,
		deliveryCity,
		deliveryState,
		deliveryPostalCode,
		deliveryCountry,
		model.ProductVariantID,
		model.AllocationStatus,
		model.ProductNameSnapshot,
		model.ProductVariantNameSnapshot,
		model.Price,
		model.PriceAdditional,
		model.Total,
		model.OutboundTrackingReference,
		model.ReturnTrackingReference,
		model.DispatchedAt,
		model.DeliveredAt,
		model.ReturnDispatchedAt,
		model.ReturnedAt,
		model.CreatedAt,
	)

	return err
}

func (r *Repository) UpdateReservation(ctx context.Context, model *models.Reservation) error {
	var query = `
		UPDATE reservations SET
			hire_start_date = $2,
			hire_end_date = $3,
			status = $4,
			allocation_status = $5,
			product_variant_id = $6,
			product_name_snapshot = $7,
			product_variant_name_snapshot = $8,
			price = $9,
			price_additional = $10,
			total = $11,
			delivery_address_line1 = $12,
			delivery_address_line2 = $13,
			delivery_address_city = $14,
			delivery_address_state = $15,
			delivery_address_postal_code = $16,
			delivery_address_country = $17,
			outbound_tracking_reference = $18,
			return_tracking_reference = $19,
			dispatched_at = $20,
			delivered_at = $21,
			return_dispatched_at = $22,
			returned_at = $23,
			notes = $24,
			updated_at = $25
		WHERE id = $1`

	var (
		deliveryLine1,
		deliveryLine2,
		deliveryCity,
		deliveryState,
		deliveryPostalCode,
		deliveryCountry *string
	)

	if model.DeliveryAddress != nil {
		deliveryLine1 = &model.DeliveryAddress.Line1
		deliveryLine2 = model.DeliveryAddress.Line2
		deliveryCity = &model.DeliveryAddress.City
		deliveryState = &model.DeliveryAddress.State
		deliveryPostalCode = &model.DeliveryAddress.PostalCode
		deliveryCountry = &model.DeliveryAddress.Country
	}

	_, err := r.pool.Exec(ctx, query,
		model.ID,
		model.HireStartDate,
		model.HireEndDate,
		model.Status,
		model.AllocationStatus,
		model.ProductVariantID,
		model.ProductNameSnapshot,
		model.ProductVariantNameSnapshot,
		model.Price,
		model.PriceAdditional,
		model.Total,
		deliveryLine1,
		deliveryLine2,
		deliveryCity,
		deliveryState,
		deliveryPostalCode,
		deliveryCountry,
		model.OutboundTrackingReference,
		model.ReturnTrackingReference,
		model.DispatchedAt,
		model.DeliveredAt,
		model.ReturnDispatchedAt,
		model.ReturnedAt,
		model.Notes,
		model.UpdatedAt,
	)

	return err
}

func (r *Repository) DeleteReservation(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM reservations WHERE id = $1`, id)

	return err
}
