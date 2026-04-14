package service

import (
	"context"
	"errors"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/config"
	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/google/uuid"
)

var ErrReservationCancelled = errors.New("reservation cancelled")

type ReservationsService struct {
	config     config.Config
	repository repository.Repository
}

func NewReservationsService(config config.Config, repository repository.Repository) *ReservationsService {
	return &ReservationsService{
		config:     config,
		repository: repository,
	}
}

type CreateReservationParameters struct {
	HireStartDate    string
	HireEndDate      string
	ProductVariantID *uuid.UUID
	CustomerID       uuid.UUID
	DeliveryAddress  *models.Address
	Notes            *string
}

type UpdateReservationParameters struct {
	Status                    *models.ReservationStatus
	HireStartDate             *string
	HireEndDate               *string
	DeliveryAddress           **models.Address
	ProductVariantID          *uuid.UUID
	AllocationStatus          *models.AllocationStatus
	OutboundTrackingReference *string
	ReturnTrackingReference   *string
	DispatchedAt              *string
	DeliveredAt               *string
	ReturnDispatchedAt        *string
	ReturnedAt                *string
	Notes                     *string
}

func (s *ReservationsService) resolveProductVariant(ctx context.Context, variantID uuid.UUID, v models.Validation) (*models.ProductVariant, *models.Product, error) {
	variant, err := s.repository.GetProductVariant(ctx, variantID)

	if err != nil {
		if errors.Is(err, repository.ErrNoRows) {
			v["productVariantId"] = "Product variant does not exist"
			return nil, nil, nil
		}

		return nil, nil, err
	}

	product, err := s.repository.GetProduct(ctx, variant.ProductID)

	if err != nil {
		return nil, nil, err
	}

	return variant, product, nil
}

func (s *ReservationsService) Create(ctx context.Context, parameters CreateReservationParameters) (*models.Reservation, models.Validation, error) {
	var validation = make(models.Validation)

	hireStartDate, hireEndDate := validateHireDates(&parameters.HireStartDate, &parameters.HireEndDate, s.config.MinDaysBeforeReservation, s.config.MaxReservationDays, validation)

	if parameters.CustomerID == uuid.Nil {
		validation["customerId"] = "Customer is required"
	} else {
		_, err := s.repository.GetCustomer(ctx, parameters.CustomerID)

		if err != nil {
			if errors.Is(err, repository.ErrNoRows) {
				validation["customerId"] = "Customer does not exist"
			} else {
				return nil, nil, err
			}
		}
	}

	var productVariant *models.ProductVariant
	var product *models.Product

	if parameters.ProductVariantID != nil {
		var err error

		productVariant, product, err = s.resolveProductVariant(ctx, *parameters.ProductVariantID, validation)

		if err != nil {
			return nil, nil, err
		}
	}

	if parameters.DeliveryAddress != nil {
		validateAddress("deliveryAddress", parameters.DeliveryAddress, validation)
	}

	if len(validation) > 0 {
		return nil, validation, nil
	}

	var model = &models.Reservation{
		ID:               uuid.New(),
		HireStartDate:    hireStartDate,
		HireEndDate:      hireEndDate,
		Status:           models.ReservationStatusDraft,
		ProductVariantID: parameters.ProductVariantID,
		CustomerID:       parameters.CustomerID,
		DeliveryAddress:  parameters.DeliveryAddress,
		Notes:            parameters.Notes,
		CreatedAt:        time.Now().UTC(),
	}

	if product != nil {
		applyProduct(model, productVariant, product)
	}

	if err := s.repository.CreateReservation(ctx, model); err != nil {
		return nil, nil, err
	}

	return model, nil, nil
}

func (s *ReservationsService) Update(ctx context.Context, model *models.Reservation, parameters UpdateReservationParameters) (models.Validation, error) {

	if model.Status == models.ReservationStatusCancelled {
		return nil, ErrReservationCancelled
	}

	var validation = make(models.Validation)

	hireStartDate, hireEndDate := validateHireDates(parameters.HireStartDate, parameters.HireEndDate, s.config.MinDaysBeforeReservation, s.config.MaxReservationDays, validation)

	if parameters.Status != nil {
		if !parameters.Status.IsValid() {
			validation["status"] = "Invalid status"
		} else if *parameters.Status == models.ReservationStatusDraft && model.Status != models.ReservationStatusDraft {
			validation["status"] = "Status cannot be changed back to draft"
		}
	}

	if parameters.ProductVariantID != nil && model.ProductVariantID != nil && !model.Status.CanChangeProductVariant() {
		validation["productVariantId"] = "Product variant cannot be changed at this stage"
	}

	effectiveVariantID := model.ProductVariantID

	if parameters.ProductVariantID != nil {
		effectiveVariantID = parameters.ProductVariantID
	}

	if parameters.AllocationStatus != nil {
		if !parameters.AllocationStatus.IsValid() {
			validation["allocationStatus"] = "Invalid allocation status"
		} else if effectiveVariantID == nil {
			validation["allocationStatus"] = "Allocation status cannot be set without a product variant"
		}
	}

	var productVariant *models.ProductVariant
	var product *models.Product

	if parameters.ProductVariantID != nil && (model.ProductVariantID == nil || model.Status.CanChangeProductVariant()) {
		var err error

		productVariant, product, err = s.resolveProductVariant(ctx, *parameters.ProductVariantID, validation)

		if err != nil {
			return nil, err
		}
	}

	if parameters.DeliveryAddress != nil && *parameters.DeliveryAddress != nil {
		validateAddress("deliveryAddress", *parameters.DeliveryAddress, validation)
	}

	dispatchedAt := parseTimestamp(parameters.DispatchedAt, "dispatchedAt", validation)
	deliveredAt := parseTimestamp(parameters.DeliveredAt, "deliveredAt", validation)
	returnDispatchedAt := parseTimestamp(parameters.ReturnDispatchedAt, "returnDispatchedAt", validation)
	returnedAt := parseTimestamp(parameters.ReturnedAt, "returnedAt", validation)

	if len(validation) > 0 {
		return validation, nil
	}

	now := time.Now().UTC()

	if parameters.HireStartDate != nil {
		model.HireStartDate = hireStartDate
	}

	if parameters.HireEndDate != nil {
		model.HireEndDate = hireEndDate
	}

	if parameters.Status != nil {
		model.Status = *parameters.Status
	}

	if parameters.AllocationStatus != nil {
		model.AllocationStatus = *parameters.AllocationStatus
	}

	if parameters.DeliveryAddress != nil {
		model.DeliveryAddress = *parameters.DeliveryAddress
	}

	if parameters.OutboundTrackingReference != nil {
		model.OutboundTrackingReference = parameters.OutboundTrackingReference
	}

	if parameters.ReturnTrackingReference != nil {
		model.ReturnTrackingReference = parameters.ReturnTrackingReference
	}

	if dispatchedAt != nil {
		model.DispatchedAt = dispatchedAt
	}

	if deliveredAt != nil {
		model.DeliveredAt = deliveredAt
	}

	if returnDispatchedAt != nil {
		model.ReturnDispatchedAt = returnDispatchedAt
	}

	if returnedAt != nil {
		model.ReturnedAt = returnedAt
	}

	if parameters.Notes != nil {
		model.Notes = parameters.Notes
	}

	if product != nil {
		model.ProductVariantID = parameters.ProductVariantID

		applyProduct(model, productVariant, product)
	}

	model.UpdatedAt = &now

	if err := s.repository.UpdateReservation(ctx, model); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *ReservationsService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteReservation(ctx, id)
}

