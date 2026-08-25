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

// GetAllWithPage usage GET /api/movies/pagination/?page={page}&pageSize={pageSize}
func (h *MovieHandler) GetAllWithPage(w http.ResponseWriter, r *http.Request) {
	// this is to avoid /api/movies/pagination/?page={page}&pageSize={pageSize}&somethingElse={somethingElse}
	allowed := map[string]bool{
		"page":     true,
		"pageSize": true,
	}

	for key := range r.URL.Query() {
		if !allowed[key] {
			WriteError(w, fmt.Errorf(
				"%w: unknown query parameter %q",
				model.ErrInvalidInput,
				key,
			))
			return
		}
	}
	// Default values
	page := 1
	pageSize := 10

	if raw := r.URL.Query().Get("page"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf(
				"%w: page must be a positive number",
				model.ErrInvalidInput,
			))
			return
		}
		page = value
	}

	if raw := r.URL.Query().Get("pageSize"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf(
				"%w: pageSize must be a positive number",
				model.ErrInvalidInput,
			))
			return
		}

		pageSize = value
	}

	movies, err := h.movieService.GetAllWithPage(
		r.Context(),
		page,
		pageSize,
	)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movies)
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
func (h *MovieHandler) GetList(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := model.MovieFilter{
		Page:     1,
		PageSize: 10,
	}

	if raw := query.Get("genre"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf("%w: genre must be a positive number", model.ErrInvalidInput))
			return
		}

		filter.GenreID = &value
	}

	if raw := query.Get("actor"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf("%w: actor must be a positive number", model.ErrInvalidInput))
			return
		}

		filter.ActorID = &value
	}

	if raw := query.Get("year"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1900 {
			WriteError(w, fmt.Errorf("%w: invalid release year", model.ErrInvalidInput))
			return
		}

		filter.Year = &value
	}

	if raw := query.Get("page"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf("%w: page must be a positive number", model.ErrInvalidInput))
			return
		}

		filter.Page = value
	}

	if raw := query.Get("pageSize"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			WriteError(w, fmt.Errorf("%w: pageSize must be a positive number", model.ErrInvalidInput))
			return
		}

		filter.PageSize = value
	}

	movies, err := h.movieService.GetList(r.Context(), filter)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movies)
}
