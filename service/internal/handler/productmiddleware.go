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

const productContextKey contextkey = "product"

func productFromContext(r *http.Request) (*models.Product, bool) {
	model, ok := r.Context().Value(productContextKey).(*models.Product)

	return model, ok
}

func (h *Handler) ProductMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		productID, err := uuid.Parse(chi.URLParam(r, "productID"))

		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		model, err := h.repository.GetProduct(r.Context(), productID)

		if errors.Is(err, repository.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if err != nil {
			writeServerError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), productContextKey, model)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
