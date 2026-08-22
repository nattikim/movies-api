package handler

import (
	"encoding/json"
	"fmt"
	"movies-api/internal/model"
	"movies-api/internal/service"
	"net/http"
)

type MovieHandler struct {
	movieService *service.MovieService
}

func NewMovieHandler(movieService *service.MovieService) *MovieHandler {
	return &MovieHandler{movieService: movieService}
}

func (h *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMovie
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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
func (h *MovieHandler) Update(w http.ResponseWriter, r *http.Request) {

}
