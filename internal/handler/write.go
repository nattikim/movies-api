package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"movies-api/internal/model"
)

// WriteJSON sends a JSON response with the specified HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, data any) { // TODO: define data type?
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// WriteError maps the error to an HTTP status code and writes a JSON error response.
func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, model.ErrNotFound), errors.Is(err, sql.ErrNoRows):
		status = http.StatusNotFound
	case errors.Is(err, model.ErrInvalidInput):
		status = http.StatusBadRequest
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
	}

	WriteJSON(w, status, model.ErrorResponse{Error: err.Error()})
}
