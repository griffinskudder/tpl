package models

import (
	"time"

	"github.com/google/uuid"
)

type ReservationStatus string

const (
	// ReservationStatusDraft is being built, not yet submitted.
	ReservationStatusDraft ReservationStatus = "draft"
	// ReservationStatusPending has been submitted and is awaiting staff review.
	ReservationStatusPending ReservationStatus = "pending"
	// ReservationStatusConfirmed means staff have reviewed and allocated inventory.
	ReservationStatusConfirmed ReservationStatus = "confirmed"
	// ReservationStatusActive means the item is packed and ready for dispatch.
	ReservationStatusActive ReservationStatus = "active"
	// ReservationStatusDispatched means the outbound parcel is in transit.
	ReservationStatusDispatched ReservationStatus = "dispatched"
	// ReservationStatusDelivered means the customer has received the items.
	ReservationStatusDelivered ReservationStatus = "delivered"
	// ReservationStatusReturnDispatched means the customer has sent the items back.
	ReservationStatusReturnDispatched ReservationStatus = "return_dispatched"
	// ReservationStatusReturned means the items have been received back at the warehouse.
	ReservationStatusReturned ReservationStatus = "returned"
	// ReservationStatusCompleted means the hire is fully closed.
	ReservationStatusCompleted ReservationStatus = "completed"
	// ReservationStatusCancelled means the reservation was cancelled.
	ReservationStatusCancelled ReservationStatus = "cancelled"
)

// CanChangeProductVariant reports whether a reservation at this status allows
// the product variant to be changed.
func (s ReservationStatus) CanChangeProductVariant() bool {
	switch s {
	case ReservationStatusDraft, ReservationStatusPending,
		ReservationStatusConfirmed, ReservationStatusActive:
		return true
	}
	return false
}

func (s ReservationStatus) IsValid() bool {
	switch s {
	case ReservationStatusDraft, ReservationStatusPending, ReservationStatusConfirmed,
		ReservationStatusActive, ReservationStatusDispatched, ReservationStatusDelivered,
		ReservationStatusReturnDispatched, ReservationStatusReturned,
		ReservationStatusCompleted, ReservationStatusCancelled:
		return true
	}
	return false
}

type AllocationStatus string

const (
	// AllocationStatusPending means no physical unit has been assigned yet.
	AllocationStatusPending AllocationStatus = "pending"
	// AllocationStatusAllocated means a specific inventory unit has been assigned.
	AllocationStatusAllocated AllocationStatus = "allocated"
)

func (s AllocationStatus) IsValid() bool {
	switch s {
	case AllocationStatusPending, AllocationStatusAllocated:
		return true
	}
	return false
}

// Reservation represents a hire order for a single product variant, covering the full
// lifecycle from initial request through dispatch, delivery, and return.
// ProductVariantID and related product fields are nil/empty until a product is selected.
// InventoryID is nil until a physical unit is allocated by staff.
type Reservation struct {
	ID                         uuid.UUID
	CustomerID                 uuid.UUID
	Status                     ReservationStatus
	HireStartDate              time.Time
	HireEndDate                time.Time
	DeliveryAddress            *Address
	ProductVariantID           *uuid.UUID
	AllocationStatus           AllocationStatus
	ProductNameSnapshot        *string
	ProductVariantNameSnapshot *string
	Price                      int64
	PriceAdditional            int64
	Total                      int64
	OutboundTrackingReference  *string
	ReturnTrackingReference    *string
	DispatchedAt               *time.Time
	DeliveredAt                *time.Time
	ReturnDispatchedAt         *time.Time
	ReturnedAt                 *time.Time
	Notes                      *string
	CreatedAt                  time.Time
	UpdatedAt                  *time.Time
}
