package handler

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, body any) {
	var buf bytes.Buffer

	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		log.Printf("could not encode response %v", err)

		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(buf.Bytes())
}

func writeServerError(w http.ResponseWriter, err error) {
	log.Print(err)

	w.WriteHeader(http.StatusInternalServerError)
}

func writeValidationError(w http.ResponseWriter, body models.Validation) {
	var buf bytes.Buffer

	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		log.Printf("could not encode validation response %v", err)

		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	w.Write(buf.Bytes())
}
