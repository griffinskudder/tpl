package handler

import (
	"net/http"
	"strings"
)

func (h *Handler) AuthorizationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		if header == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		rawKey, ok := strings.CutPrefix(header, "Bearer ")

		if !ok || rawKey == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if _, err := h.accesskeys.VerifyAccessKey(r.Context(), rawKey); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
