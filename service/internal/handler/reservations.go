package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
	"github.com/google/uuid"
)

type createReservationRequest struct {
	HireStartDate    string
	HireEndDate      string
	ProductVariantID *uuid.UUID
	CustomerID       uuid.UUID
	DeliveryAddress  *addressRequest
	Notes            *string
}

type updateReservationRequest struct {
	HireStartDate             *string
	HireEndDate               *string
	Status                    *string
	ProductVariantID          *uuid.UUID
	AllocationStatus          *string
	DeliveryAddress           **addressRequest
	OutboundTrackingReference *string
	ReturnTrackingReference   *string
	DispatchedAt              *string
	DeliveredAt               *string
	ReturnDispatchedAt        *string
	ReturnedAt                *string
	Notes                     *string
}

type reservationResponse struct {
	ID                         string           `json:"id"`
	CustomerID                 string           `json:"customerId"`
	Status                     string           `json:"status"`
	HireStartDate              string           `json:"hireStartDate"`
	HireEndDate                string           `json:"hireEndDate"`
	Notes                      *string          `json:"notes"`
	DeliveryAddress            *addressResponse `json:"deliveryAddress"`
	ProductVariantID           *string          `json:"productVariantId"`
	InventoryID                *string          `json:"inventoryId"`
	AllocationStatus           string           `json:"allocationStatus"`
	ProductNameSnapshot        *string          `json:"productNameSnapshot"`
	ProductVariantNameSnapshot *string          `json:"productVariantNameSnapshot"`
	Price                      int64            `json:"price"`
	PriceAdditional            int64            `json:"priceAdditional"`
	Total                      int64            `json:"total"`
	OutboundTrackingReference  *string          `json:"outboundTrackingReference"`
	ReturnTrackingReference    *string          `json:"returnTrackingReference"`
	DispatchedAt               *string          `json:"dispatchedAt"`
	DeliveredAt                *string          `json:"deliveredAt"`
	ReturnDispatchedAt         *string          `json:"returnDispatchedAt"`
	ReturnedAt                 *string          `json:"returnedAt"`
	CreatedAt                  string           `json:"createdAt"`
	UpdatedAt                  *string          `json:"updatedAt"`
}

func reservationToResponse(model *models.Reservation) reservationResponse {
	var updatedAt *string

	if model.UpdatedAt != nil {
		u := model.UpdatedAt.Format(time.RFC3339)
		updatedAt = &u
	}

	return reservationResponse{
		ID:                         model.ID.String(),
		CustomerID:                 model.CustomerID.String(),
		Status:                     string(model.Status),
		HireStartDate:              model.HireStartDate.Format(time.DateOnly),
		HireEndDate:                model.HireEndDate.Format(time.DateOnly),
		Notes:                      model.Notes,
		DeliveryAddress:            addressToResponse(model.DeliveryAddress),
		ProductVariantID:           uuidPtrToStringPtr(model.ProductVariantID),
		AllocationStatus:           string(model.AllocationStatus),
		ProductNameSnapshot:        model.ProductNameSnapshot,
		ProductVariantNameSnapshot: model.ProductVariantNameSnapshot,
		Price:                      model.Price,
		PriceAdditional:            model.PriceAdditional,
		Total:                      model.Total,
		OutboundTrackingReference:  model.OutboundTrackingReference,
		ReturnTrackingReference:    model.ReturnTrackingReference,
		DispatchedAt:               timePtrToStringPtr(model.DispatchedAt),
		DeliveredAt:                timePtrToStringPtr(model.DeliveredAt),
		ReturnDispatchedAt:         timePtrToStringPtr(model.ReturnDispatchedAt),
		ReturnedAt:                 timePtrToStringPtr(model.ReturnedAt),
		CreatedAt:                  model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:                  updatedAt,
	}
}

func (h *Handler) CreateReservation(w http.ResponseWriter, r *http.Request) {
	var request createReservationRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	ctx := r.Context()

	model, validation, err := h.reservations.CreateReservation(ctx, service.CreateReservationParameters{
		HireStartDate:    request.HireStartDate,
		HireEndDate:      request.HireEndDate,
		CustomerID:       request.CustomerID,
		ProductVariantID: request.ProductVariantID,
		DeliveryAddress:  addressRequestToModel(request.DeliveryAddress),
		Notes:            request.Notes,
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	w.Header().Set("Location", r.URL.Path+"/"+model.ID.String())
	writeJSON(w, http.StatusCreated, reservationToResponse(model))
}

func (h *Handler) GetReservation(w http.ResponseWriter, r *http.Request) {
	model, _ := reservationFromContext(r)

	writeJSON(w, http.StatusOK, reservationToResponse(model))
}

func (h *Handler) UpdateReservation(w http.ResponseWriter, r *http.Request) {
	var request updateReservationRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	model, _ := reservationFromContext(r)

	ctx := r.Context()

	var status *models.ReservationStatus
	if request.Status != nil {
		s := models.ReservationStatus(*request.Status)
		status = &s
	}

	var allocationStatus *models.AllocationStatus
	if request.AllocationStatus != nil {
		a := models.AllocationStatus(*request.AllocationStatus)
		allocationStatus = &a
	}

	validation, err := h.reservations.UpdateReservation(ctx, model, service.UpdateReservationParameters{
		HireStartDate:             request.HireStartDate,
		HireEndDate:               request.HireEndDate,
		Status:                    status,
		ProductVariantID:          request.ProductVariantID,
		AllocationStatus:          allocationStatus,
		DeliveryAddress:           addressUpdateToModel(request.DeliveryAddress),
		OutboundTrackingReference: request.OutboundTrackingReference,
		ReturnTrackingReference:   request.ReturnTrackingReference,
		DispatchedAt:              request.DispatchedAt,
		DeliveredAt:               request.DeliveredAt,
		ReturnDispatchedAt:        request.ReturnDispatchedAt,
		ReturnedAt:                request.ReturnedAt,
		Notes:                     request.Notes,
	})

	if errors.Is(err, service.ErrReservationCancelled) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, http.StatusOK, reservationToResponse(model))
}

func (h *Handler) DeleteReservation(w http.ResponseWriter, r *http.Request) {
	model, _ := reservationFromContext(r)

	ctx := r.Context()

	err := h.repository.DeleteReservation(ctx, model.ID)

	if err != nil {
		writeServerError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

