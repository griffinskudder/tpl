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

const customerContextKey contextkey = "customer"

func customerFromContext(r *http.Request) (*models.Customer, bool) {
	model, ok := r.Context().Value(customerContextKey).(*models.Customer)

	return model, ok
}

func (h *Handler) CustomerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		customerID, err := uuid.Parse(chi.URLParam(r, "customerID"))

		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		model, err := h.repository.GetCustomer(r.Context(), customerID)

		if errors.Is(err, repository.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if err != nil {
			writeServerError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), customerContextKey, model)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
