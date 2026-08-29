package api

import (
	"net/http"

	"movies-api/internal/handler"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "movies-api/docs"
)

// Router configures and returns the application's HTTP multiplexer with all API routes and middleware.
func Router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)

	mux.HandleFunc("POST /api/movies", h.Movie.Create)
	mux.HandleFunc("GET /api/movies", h.Movie.GetList)
	mux.HandleFunc("GET /api/movies/search", h.Movie.Search)
	mux.HandleFunc("GET /api/movies/{id}", h.Movie.GetByID)
	mux.HandleFunc("PATCH /api/movies/{id}", h.Movie.Update)
	mux.HandleFunc("DELETE /api/movies/{id}", h.Movie.Delete)

	mux.HandleFunc("POST /api/movies/{id}/genres", h.Movie.AddGenres)
	mux.HandleFunc("POST /api/movies/{id}/actors", h.Movie.AddActors)
	mux.HandleFunc("GET /api/movies/{id}/actors", h.Movie.GetActors)

	mux.HandleFunc("POST /api/genres", h.Genre.Create)
	mux.HandleFunc("GET /api/genres", h.Genre.GetAll)
	mux.HandleFunc("GET /api/genres/{id}", h.Genre.GetByID)
	mux.HandleFunc("PATCH /api/genres/{id}", h.Genre.Update)
	mux.HandleFunc("DELETE /api/genres/{id}", h.Genre.Delete)

	mux.HandleFunc("POST /api/actors", h.Actor.Create)
	mux.HandleFunc("GET /api/actors", h.Actor.GetAll)
	mux.HandleFunc("GET /api/actors/{id}", h.Actor.GetByID)
	mux.HandleFunc("PATCH /api/actors/{id}", h.Actor.Update)
	mux.HandleFunc("DELETE /api/actors/{id}", h.Actor.Delete)

	//Swagger
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	return mux
}
