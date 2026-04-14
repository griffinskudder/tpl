package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const productvariantContextKey contextkey = "productvariant"

func productvariantFromContext(r *http.Request) (*models.ProductVariant, bool) {
	model, ok := r.Context().Value(productvariantContextKey).(*models.ProductVariant)

	return model, ok
}

func (h *Handler) ProductVariantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		variantID, err := uuid.Parse(chi.URLParam(r, "variantID"))

		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		model, err := h.repository.GetProductVariant(r.Context(), variantID)

		if errors.Is(err, repository.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if err != nil {
			writeServerError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), productvariantContextKey, model)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
