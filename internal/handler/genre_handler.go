package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"movies-api/internal/model"
	"movies-api/internal/service"
)

type GenreHandler struct {
	genreService *service.GenreService
}

func NewGenreHandler(genreService *service.GenreService) *GenreHandler {
	return &GenreHandler{genreService: genreService}
}

func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateGenre
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	// TODO: set context timeout on requests?

	genre, err := h.genreService.Create(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, genre)
}

func (h *GenreHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: genre id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': genre id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	genre, err := h.genreService.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, genre)
}

func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	genres, err := h.genreService.GetAll(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, genres)
}

func (h *GenreHandler) Update(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: genre id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': genre id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	var req model.UpdateGenre
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	genre, err := h.genreService.Update(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, genre)
}

func (h *GenreHandler) Delete(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: genre id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': genre id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	force := r.URL.Query().Get("force") == "true"

	if err := h.genreService.Delete(r.Context(), id, force); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
