package handler

import "movies-api/internal/service"

type Handler struct {
	Genre *GenreHandler
	Movie *MovieHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		Genre: NewGenreHandler(s.GenreService),
		Movie: NewMovieHandler(s.MovieService),
	}
}
