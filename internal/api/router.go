package api

import (
	"net/http"

	"movies-api/internal/handler"
)

func router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)
  
  mux.HandleFunc("POST /api/movie", h.Movie.Create)
	mux.HandleFunc("GET /api/movie", h.Movie.GetAll)

	mux.HandleFunc("POST /api/genres", h.Genre.Create)
	mux.HandleFunc("GET /api/genres", h.Genre.GetAll)
	mux.HandleFunc("GET /api/genres/{id}", h.Genre.GetByID)

	return mux
}
