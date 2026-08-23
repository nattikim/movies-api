package handler

import "movies-api/internal/service"

type Handler struct {
	Genre *GenreHandler
	Actor *ActorHandler
	Movie *MovieHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		Genre: NewGenreHandler(s.GenreService),
		Actor: NewActorHandler(s.ActorService),
		Movie: NewMovieHandler(s.MovieService),
	}
}
