package handler

import (
	"net/http"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
)

type createVariantRequest struct {
	Name string `json:"name"`
}

type updateVariantRequest struct {
	Name *string `json:"name"`
}

type productVariantResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ProductID string  `json:"productId"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt *string `json:"updatedAt"`
}

type productVariantListResponse struct {
	Variants []productVariantResponse `json:"variants"`
}

func productVariantToResponse(model *models.ProductVariant) productVariantResponse {
	var updatedAt *string

	if model.UpdatedAt != nil {
		u := model.UpdatedAt.Format(time.RFC3339)
		updatedAt = &u
	}

	return productVariantResponse{
		ID:        model.ID.String(),
		Name:      model.Name,
		ProductID: model.ProductID.String(),
		CreatedAt: model.CreatedAt.Format(time.RFC3339),
		UpdatedAt: updatedAt,
	}
}

func (h *Handler) ListProductVariants(w http.ResponseWriter, r *http.Request) {
	product, _ := productFromContext(r)

	ctx := r.Context()

	collection, err := h.repository.QueryProductVariants(ctx, &repository.ProductVariantFilters{
		ProductID: &product.ID,
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	response := make([]productVariantResponse, len(collection))

	for i, model := range collection {
		response[i] = productVariantToResponse(model)
	}

	writeJSON(w, http.StatusOK, productVariantListResponse{
		Variants: response,
	})
}

func (h *Handler) CreateProductVariant(w http.ResponseWriter, r *http.Request) {
	var request createVariantRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	product, _ := productFromContext(r)

	ctx := r.Context()

	model, validation, err := h.products.CreateProductVariant(ctx, service.CreateProductVariantParameters{
		Name:      request.Name,
		ProductID: product.ID,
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
	writeJSON(w, http.StatusCreated, productVariantToResponse(model))
}

func (h *Handler) GetProductVariant(w http.ResponseWriter, r *http.Request) {
	model, _ := productvariantFromContext(r)

	writeJSON(w, http.StatusOK, productVariantToResponse(model))
}

func (h *Handler) UpdateProductVariant(w http.ResponseWriter, r *http.Request) {
	var request updateVariantRequest

	if !decodeJSON(w, r, &request) {
		return
	}

	model, _ := productvariantFromContext(r)

	ctx := r.Context()

	validation, err := h.products.UpdateProductVariant(ctx, model, service.UpdateProductVariantParameters{
		Name: request.Name,
	})

	if err != nil {
		writeServerError(w, err)
		return
	}

	if len(validation) > 0 {
		writeValidationError(w, validation)
		return
	}

	writeJSON(w, http.StatusOK, productVariantToResponse(model))
}

func (h *Handler) DeleteProductVariant(w http.ResponseWriter, r *http.Request) {
	model, _ := productvariantFromContext(r)

	ctx := r.Context()

	err := h.repository.DeleteProductVariant(ctx, model.ID)

	if err != nil {
		writeServerError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
