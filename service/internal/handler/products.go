package handler

import (
	"net/http"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
)

type createProductRequest struct {
	Name            string `json:"name"`
	Price           int64  `json:"price"`
	PriceAdditional int64  `json:"priceAdditional"`
}

type updateProductRequest struct {
	Name            *string `json:"name"`
	Price           *int64  `json:"price"`
	PriceAdditional *int64  `json:"priceAdditional"`
}

type productResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Price           int64   `json:"price"`
	PriceAdditional int64   `json:"priceAdditional"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       *string `json:"updatedAt"`
}

type productListResponse struct {
	Products []productResponse `json:"products"`
}

func productToResponse(model *models.Product) productResponse {
	var updatedAt *string

	if model.UpdatedAt != nil {
		u := model.UpdatedAt.Format(time.RFC3339)
		updatedAt = &u
	}

	return productResponse{
		ID:              model.ID.String(),
		Name:            model.Name,
		Price:           model.Price,
		PriceAdditional: model.PriceAdditional,
		CreatedAt:       model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       updatedAt,
	}
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	collection, err := h.repository.ListProducts(ctx)

	if err != nil {
		writeServerError(w, err)
		return
	}

	response := make([]productResponse, len(collection))

	for i, model := range collection {
		response[i] = productToResponse(model)
	}

	writeJSON(w, http.StatusOK, productListResponse{
		Products: response,
	})
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var request createProductRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	ctx := r.Context()

	model, validation, err := h.products.CreateProduct(ctx, service.CreateProductParameters{
		Name:            request.Name,
		Price:           request.Price,
		PriceAdditional: request.PriceAdditional,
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
	writeJSON(w, http.StatusCreated, productToResponse(model))
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	model, _ := productFromContext(r)

	writeJSON(w, http.StatusOK, productToResponse(model))
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	var request updateProductRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	model, _ := productFromContext(r)

	ctx := r.Context()

	validation, err := h.products.UpdateProduct(ctx, model, service.UpdateProductParameters{
		Name:            request.Name,
		Price:           request.Price,
		PriceAdditional: request.PriceAdditional,
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, http.StatusOK, productToResponse(model))
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	model, _ := productFromContext(r)

	ctx := r.Context()

	err := h.repository.DeleteProduct(ctx, model.ID)

	if err != nil {
		writeServerError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
