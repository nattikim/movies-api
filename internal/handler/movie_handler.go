package handler

import (
	"encoding/json"
	"fmt"
	"movies-api/internal/model"
	"movies-api/internal/service"
	"net/http"
	"strconv"
	"strings"
)

type MovieHandler struct {
	movieService *service.MovieService
}

func NewMovieHandler(movieService *service.MovieService) *MovieHandler {
	return &MovieHandler{movieService: movieService}
}

func (h *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMovie
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: invalid request body", model.ErrInvalidInput))
		return
	}

	movie, err := h.movieService.Create(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, movie)
}
func (h *MovieHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	movies, err := h.movieService.GetAll(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movies)
}
func (h *MovieHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))
	if idRaw == "" {
		WriteError(w, fmt.Errorf("%w: movie id is required", model.ErrInvalidInput))
		return
	}
	id, err := strconv.Atoi(idRaw)
	if err != nil || id < 1 {
		WriteError(w, fmt.Errorf(
			"%w: movie id must be a positive number",
			model.ErrInvalidInput,
		))
		return
	}

	if err := h.movieService.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func (h *MovieHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))
	if idRaw == "" {
		WriteError(w, fmt.Errorf("%w: movie id is required", model.ErrInvalidInput))
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		WriteError(w, fmt.Errorf(
			"%w: movie id must be a positive number",
			model.ErrInvalidInput,
		))
		return
	}

	movie, err := h.movieService.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movie)
}
func (h *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		WriteError(w, fmt.Errorf("%w: invalid movie id", model.ErrInvalidInput))
		return
	}

	var req model.UpdateMovieRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf(
			"%w: request body: %w",
			model.ErrInvalidInput,
			err,
		))
		return
	}
	movie, err := h.movieService.Update(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movie)
}

func (h *MovieHandler) AddGenres(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))

	movieID, err := strconv.Atoi(idRaw)
	if err != nil || movieID < 1 {
		WriteError(w, fmt.Errorf(
			"%w: movie id must be a positive number",
			model.ErrInvalidInput,
		))
		return
	}

	var req model.AddGenresToMovieRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	if err := h.movieService.AddGenres(
		r.Context(),
		movieID,
		req.GenreIDs,
	); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func (h *MovieHandler) AddActors(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))

	movieID, err := strconv.Atoi(idRaw)
	if err != nil || movieID < 1 {
		WriteError(w, fmt.Errorf("%w: movie id must be a positive number", model.ErrInvalidInput))
		return
	}

	var req model.AddActorsToMovieRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	if err := h.movieService.AddActors(
		r.Context(),
		movieID,
		req.ActorIDs,
	); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
