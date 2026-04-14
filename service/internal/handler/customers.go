package handler

import (
	"net/http"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
)

type createCustomerRequest struct {
	Name            string          `json:"name"`
	Surname         string          `json:"surname"`
	Email           string          `json:"email"`
	Phone           string          `json:"phone"`
	Subject         *string         `json:"subject"`
	BillingAddress  *addressRequest `json:"billingAddress"`
	ShippingAddress *addressRequest `json:"shippingAddress"`
}

type updateCustomerRequest struct {
	Name            *string          `json:"name"`
	Surname         *string          `json:"surname"`
	Email           *string          `json:"email"`
	Phone           *string          `json:"phone"`
	Subject         *string          `json:"subject"`
	BillingAddress  **addressRequest `json:"billingAddress"`
	ShippingAddress **addressRequest `json:"shippingAddress"`
}

type customerResponse struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Surname         string           `json:"surname"`
	Email           string           `json:"email"`
	Phone           string           `json:"phone"`
	Subject         *string          `json:"subject"`
	BillingAddress  *addressResponse `json:"billingAddress"`
	ShippingAddress *addressResponse `json:"shippingAddress"`
	CreatedAt       string           `json:"createdAt"`
	UpdatedAt       *string          `json:"updatedAt"`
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
	filters := &repository.CustomerFilters{}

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

	writeJSON(w, http.StatusOK, customerListResponse{
		Customers: response,
	})
}

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var request createCustomerRequest

	if !decodeJSON(w, r, &request) {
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

	w.Header().Set("Location", r.URL.Path+"/"+model.ID.String())
	writeJSON(w, http.StatusCreated, customerToResponse(model))
}

func (h *Handler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	model, _ := customerFromContext(r)

	writeJSON(w, http.StatusOK, customerToResponse(model))
}

func (h *Handler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	var request updateCustomerRequest

	if !decodeJSON(w, r, &request) {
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
		BillingAddress:  addressUpdateToModel(request.BillingAddress),
		ShippingAddress: addressUpdateToModel(request.ShippingAddress),
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, http.StatusOK, customerToResponse(model))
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

