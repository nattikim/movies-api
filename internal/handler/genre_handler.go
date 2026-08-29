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

// Create creates a new genre.
//
// @Summary Create genre
// @Description Creates a new genre
// @Tags genres
// @Accept json
// @Produce json
// @Param genre body model.CreateGenre true "Genre"
// @Success 201 {object} model.Genre
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/genres [post]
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

// GetByID returns a genre by ID.
// @Summary Get genre by ID
// @Description Returns the genre with the specified ID
// @Tags genres
// @Produce json
// @Param id path int true "Genre ID"
// @Success 200 {object} model.Genre
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/genres/{id} [get]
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

// GetAll returns all genres.
// @Summary Get all genres
// @Description Returns a list of all genres
// @Tags genres
// @Produce json
// @Success 200 {array} model.Genre
// @Failure 500 {object} model.ErrorResponse
// @Router /api/genres [get]
func (h *GenreHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	genres, err := h.genreService.GetAll(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, genres)
}

// Update partially updates a genre.
// @Summary Update genre
// @Description Partially updates the genre with the specified ID
// @Tags genres
// @Accept json
// @Produce json
// @Param id path int true "Genre ID"
// @Param genre body model.UpdateGenre true "Fields to update"
// @Success 200 {object} model.Genre
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/genres/{id} [patch]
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

// Delete deletes a genre.
// @Summary Delete genre
// @Description Deletes the genre with the specified ID. A genre that is currently related to a movie cannot be deleted.
// @Tags genres
// @Param id path int true "Genre ID"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/genres/{id} [delete]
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
