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

const reservationContextKey contextkey = "reservation"

func reservationFromContext(r *http.Request) (*models.Reservation, bool) {
	model, ok := r.Context().Value(reservationContextKey).(*models.Reservation)

	return model, ok
}

func (h *Handler) ReservationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reservationID, err := uuid.Parse(chi.URLParam(r, "reservationID"))

		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		model, err := h.repository.GetReservation(r.Context(), reservationID)

		if errors.Is(err, repository.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if err != nil {
			writeServerError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), reservationContextKey, model)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
