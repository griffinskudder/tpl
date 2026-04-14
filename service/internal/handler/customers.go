package handler

import (
	"net/http"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
)

type addressRequest struct {
	Line1      string  `json:"line1"`
	Line2      *string `json:"line2"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	PostalCode string  `json:"postalCode"`
	Country    string  `json:"country"`
}

type customerRequest struct {
	Name            string          `json:"name"`
	Surname         string          `json:"surname"`
	Email           string          `json:"email"`
	Phone           string          `json:"phone"`
	Subject         *string         `json:"subject"`
	BillingAddress  *addressRequest `json:"billingAddress"`
	ShippingAddress *addressRequest `json:"shippingAddress"`
}

type addressResponse struct {
	Line1      string  `json:"line1"`
	Line2      *string `json:"line2"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	PostalCode string  `json:"postalCode"`
	Country    string  `json:"country"`
}

type customerResponse struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Surname         string           `json:"surname"`
	Email           string           `json:"email"`
	Phone           string           `json:"phone"`
	Subject         *string          `json:"subject"`
	Invitation      *string          `json:"invitation"`
	BillingAddress  *addressResponse `json:"billingAddress"`
	ShippingAddress *addressResponse `json:"shippingAddress"`
	CreatedAt       string           `json:"createdAt"`
	UpdatedAt       *string          `json:"updatedAt"`
}

func addressToResponse(a *models.Address) *addressResponse {
	if a == nil {
		return nil
	}
	return &addressResponse{
		Line1:      a.Line1,
		Line2:      a.Line2,
		City:       a.City,
		State:      a.State,
		PostalCode: a.PostalCode,
		Country:    a.Country,
	}
}

func addressRequestToModel(a *addressRequest) *models.Address {
	if a == nil {
		return nil
	}
	return &models.Address{
		Line1:      a.Line1,
		Line2:      a.Line2,
		City:       a.City,
		State:      a.State,
		PostalCode: a.PostalCode,
		Country:    a.Country,
	}
}

func customerToResponse(model *models.Customer) customerResponse {
	var updatedAt *string

	if model.UpdatedAt != nil {
		u := model.UpdatedAt.Format(time.RFC3339)
		updatedAt = &u
	}

	return customerResponse{
		ID:              model.ID.String(),
		Name:            model.Name,
		Surname:         model.Surname,
		Email:           model.Email,
		Phone:           model.Phone,
		Subject:         model.Subject,
		Invitation:      model.Invitation,
		BillingAddress:  addressToResponse(model.BillingAddress),
		ShippingAddress: addressToResponse(model.ShippingAddress),
		CreatedAt:       model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       updatedAt,
	}
}

type customerListResponse struct {
	Customers []customerResponse `json:"customers"`
}

func (h *Handler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	var filters = &repository.CustomerFilters{}

	if subject := r.URL.Query().Get("subject"); subject != "" {
		filters.Subject = &subject
	}

	ctx := r.Context()

	collection, err := h.repository.QueryCustomers(ctx, filters)

	if err != nil {
		writeServerError(w, err)
		return
	}

	response := make([]customerResponse, len(collection))

	for i, model := range collection {
		response[i] = customerToResponse(model)
	}

	writeJSON(w, customerListResponse{
		Customers: response,
	})
}

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var request customerRequest

	if ok := decodeJSON(w, r, &request); !ok {
		return
	}

	ctx := r.Context()

	model, validation, err := h.customers.CreateCustomer(ctx, service.CreateCustomerParameters{
		Name:            request.Name,
		Surname:         request.Surname,
		Email:           request.Email,
		Phone:           request.Phone,
		Subject:         request.Subject,
		BillingAddress:  addressRequestToModel(request.BillingAddress),
		ShippingAddress: addressRequestToModel(request.ShippingAddress),
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, customerToResponse(model))
}

func (h *Handler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	model, _ := customerFromContext(r)

	writeJSON(w, customerToResponse(model))
}

func (h *Handler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	var request customerRequest

	if ok := decodeJSON(w, r, &request); !ok {
		return
	}

	model, _ := customerFromContext(r)

	ctx := r.Context()

	validation, err := h.customers.UpdateCustomer(ctx, model, service.UpdateCustomerParameters{
		Name:            request.Name,
		Surname:         request.Surname,
		Email:           request.Email,
		Phone:           request.Phone,
		Subject:         request.Subject,
		BillingAddress:  addressRequestToModel(request.BillingAddress),
		ShippingAddress: addressRequestToModel(request.ShippingAddress),
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, customerToResponse(model))
}

func (h *Handler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	model, _ := customerFromContext(r)

	ctx := r.Context()

	err := h.repository.DeleteCustomer(ctx, model.ID)

	if err != nil {
		writeServerError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
