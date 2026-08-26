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

	allowedQueries := map[string]bool{
		"genreId":     true,
		"actorId":     true,
		"releaseYear": true,
		"page":        true,
		"size":        true,
	}

	for key := range query {
		if !allowedQueries[key] {
			WriteError(w, fmt.Errorf(
				"%w: unknown query parameter %q",
				model.ErrInvalidInput,
				key,
			))
			return
		}
	}
	filter := model.MovieFilter{
		Page:     1,
		PageSize: 10,
	}

	genreID, err := getPositiveIntQuery(query, "genreId")
	if err != nil {
		WriteError(w, err)
		return
	}
	filter.GenreID = genreID

	actorID, err := getPositiveIntQuery(query, "actorId")
	if err != nil {
		WriteError(w, err)
		return
	}
	filter.ActorID = actorID

	year, err := getPositiveIntQuery(query, "releaseYear")
	if err != nil {
		WriteError(w, err)
		return
	}

	if year != nil && *year < 1900 {
		WriteError(w, fmt.Errorf("%w: year cannot be earlier than 1900", model.ErrInvalidInput))
		return
	}
	filter.Year = year

	page, err := getNonNegativeIntQuery(query, "page")
	if err != nil {
		WriteError(w, err)
		return
	}
	if page != nil {
		filter.Page = *page
	}

	pageSize, err := getPositiveIntQuery(query, "pageSize")
	if err != nil {
		WriteError(w, err)
		return
	}
	if pageSize != nil {
		filter.PageSize = *pageSize
	}

	movies, err := h.movieService.GetList(r.Context(), filter)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movies)
}
func getPositiveIntQuery(query map[string][]string, key string) (*int, error) {
	values, exists := query[key]
	if !exists {
		return nil, nil
	}

	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return nil, fmt.Errorf("%w: %s cannot be empty", model.ErrInvalidInput, key)
	}

	value, err := strconv.Atoi(values[0])
	if err != nil || value < 1 {
		return nil, fmt.Errorf("%w: %s must be a positive number", model.ErrInvalidInput, key)
	}

	return &value, nil
}
func getNonNegativeIntQuery(query map[string][]string, key string) (*int, error) {
	values, exists := query[key]
	if !exists {
		return nil, nil
	}

	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return nil, fmt.Errorf("%w: %s cannot be empty", model.ErrInvalidInput, key)
	}

	value, err := strconv.Atoi(values[0])
	if err != nil || value < 0 {
		return nil, fmt.Errorf("%w: %s must be zero or a positive number", model.ErrInvalidInput, key)
	}

	return &value, nil
}
