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

// @Summary Create movie
// @Description Creates a movie with title, release year, duration, and optional actor and genre IDs
// @Tags movies
// @Accept json
// @Produce json
// @Param movie body model.CreateMovie true "Movie"
// @Success 201 {object} model.MovieResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies [post]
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

// Delete deletes a movie and its related actor and genre relationships.
// @Summary Delete movie
// @Description Deletes a movie and all of its relationships from movie_actors and movie_genres
// @Tags movies
// @Produce json
// @Param id path int true "Movie ID"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/{id} [delete]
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

// @Summary Get movie by ID
// @Description Returns a movie including actor and genre IDs
// @Tags movies
// @Produce json
// @Param id path int true "Movie ID"
// @Success 200 {object} model.MovieResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /api/movies/{id} [get]
func (h *MovieHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))
	if idRaw == "" {
		WriteError(w, fmt.Errorf("%w: movie id is required", model.ErrInvalidInput))
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		WriteError(w, fmt.Errorf("%w: movie id must be a positive number", model.ErrInvalidInput))
		return
	}

	movie, err := h.movieService.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movie)
}

// Update partially updates a movie and its actor and genre relationships.
// @Summary Update movie
// @Description Partially updates a movie. Title, release year, duration, actors, and genres are optional. If actors or genres are provided, the existing relationships are replaced with the provided IDs.
// @Tags movies
// @Accept json
// @Produce json
// @Param id path int true "Movie ID"
// @Param movie body model.UpdateMovieRequest true "Fields to update"
// @Success 200 {object} model.MovieResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/{id} [patch]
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
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}
	movie, err := h.movieService.Update(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movie)
}

// AddGenres adds genres to a movie.
// @Summary Add genres to movie
// @Description Adds one or more existing genres to a movie
// @Tags movies
// @Accept json
// @Produce json
// @Param id path int true "Movie ID"
// @Param genres body []int true "Genre IDs"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/{id}/genres [post]
func (h *MovieHandler) AddGenres(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))

	movieID, err := strconv.Atoi(idRaw)
	if err != nil || movieID < 1 {
		WriteError(w, fmt.Errorf("%w: movie id must be a positive number", model.ErrInvalidInput))
		return
	}

	var req model.AddGenresToMovieRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	if err := h.movieService.AddGenres(r.Context(), movieID, req.GenreIDs); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AddActors adds actors to a movie.
// @Summary Add actors to movie
// @Description Adds one or more existing actors to a movie
// @Tags movies
// @Accept json
// @Produce json
// @Param id path int true "Movie ID"
// @Param actors body []int true "Actor IDs"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/{id}/actors [post]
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

	if err := h.movieService.AddActors(r.Context(), movieID, req.ActorIDs); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetActors returns all actors related to a movie.
// @Summary Get movie actors
// @Description Returns all actors related to the specified movie
// @Tags movies
// @Produce json
// @Param id path int true "Movie ID"
// @Success 200 {array} model.Actor
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/{id}/actors [get]
func (h *MovieHandler) GetActors(w http.ResponseWriter, r *http.Request) {
	idRaw := strings.TrimSpace(r.PathValue("id"))
	movieID, err := strconv.Atoi(idRaw)
	if err != nil || movieID < 1 {
		WriteError(w, fmt.Errorf("%w: movie id must be a positive number", model.ErrInvalidInput))
		return
	}
	actors, err := h.movieService.GetActors(r.Context(), movieID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, actors)
}

// GetList returns movies with optional filtering and pagination.
//
// @Summary Get movies
// @Description Returns a paginated list of movies. Supports optional filtering by genre, actor, and release year.
// @Tags movies
// @Produce json
// @Param genre query int false "Filter by genre ID"
// @Param actor query int false "Filter by actor ID"
// @Param year query int false "Filter by release year"
// @Param page query int false "Page number, starting from 0" default(0)
// @Param size query int false "Page size" default(10)
// @Success 200 {array} model.MovieResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies [get]
func (h *MovieHandler) GetList(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	allowedQueries := map[string]bool{
		"genre": true,
		"actor": true,
		"year":  true,
		"page":  true,
		"size":  true,
	}

	for key := range query {
		if !allowedQueries[key] {
			WriteError(w, fmt.Errorf("%w: unknown query parameter %q", model.ErrInvalidInput, key))
			return
		}
	}
	filter := model.MovieFilter{
		Page:     0,
		PageSize: 10,
	}

	genreID, err := getPositiveIntQuery(query, "genre")
	if err != nil {
		WriteError(w, err)
		return
	}
	filter.GenreID = genreID

	actorID, err := getPositiveIntQuery(query, "actor")
	if err != nil {
		WriteError(w, err)
		return
	}
	filter.ActorID = actorID

	year, err := getPositiveIntQuery(query, "year")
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

	pageSize, err := getPositiveIntQuery(query, "size")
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

// Search searches movies by title.
// @Summary Search movies by title
// @Description Returns movies matching the provided title
// @Tags movies
// @Produce json
// @Param title query string true "Movie title to search for"
// @Success 200 {array} model.MovieResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/movies/search [get]
func (h *MovieHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	allowed := map[string]bool{
		"title": true,
	}

	for key := range query {
		if !allowed[key] {
			WriteError(w, fmt.Errorf("%w: unknown query parameter %q", model.ErrInvalidInput, key))
			return
		}
	}

	title := strings.TrimSpace(query.Get("title"))
	if title == "" {
		WriteError(w, fmt.Errorf("%w: title query parameter is required", model.ErrInvalidInput))
		return
	}

	movies, err := h.movieService.SearchByTitle(r.Context(), title)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, movies)
}

// getPositiveIntQuery is a helper function to validate query fields existence and query values are positive integers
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

// getNonNegativeIntQuery is a helper function to validate query fields existence and query values are non negative integers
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
