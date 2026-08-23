package api

import (
	"net/http"

	"movies-api/internal/handler"
)

func router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)

	mux.HandleFunc("POST /api/movies", h.Movie.Create)
	mux.HandleFunc("GET /api/movies", h.Movie.GetAll)
<<<<<<< HEAD
	mux.HandleFunc("GET /api/movies/paginated/", h.Movie.GetAllWithPage)
=======
	mux.HandleFunc("GET /api/movies/page", h.Movie.GetAllWithPage)
>>>>>>> 4c67dbf (added pagination to router handler and repo)
	mux.HandleFunc("GET /api/movies/{id}", h.Movie.GetByID)
	mux.HandleFunc("PATCH /api/movies/{id}", h.Movie.Update)
	mux.HandleFunc("DELETE /api/movies/{id}", h.Movie.Delete)

	mux.HandleFunc("POST /api/movies/{id}/genres", h.Movie.AddGenres)
	mux.HandleFunc("POST /api/movies/{id}/actors", h.Movie.AddActors)

	mux.HandleFunc("POST /api/genres", h.Genre.Create)
	mux.HandleFunc("GET /api/genres", h.Genre.GetAll)
	mux.HandleFunc("GET /api/genres/{id}", h.Genre.GetByID)
	mux.HandleFunc("PATCH /api/genres/{id}", h.Genre.Update)
	mux.HandleFunc("DELETE /api/genres/{id}", h.Genre.Delete)

	mux.HandleFunc("POST /api/actors", h.Actor.Create)
	mux.HandleFunc("GET /api/actors", h.Actor.GetAll)
	mux.HandleFunc("GET /api/actors/{id}", h.Actor.GetByID)
	mux.HandleFunc("PATCH /api/actors/{id}", h.Actor.Update)

	return mux
}
