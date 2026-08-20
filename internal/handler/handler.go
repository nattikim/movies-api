package handler

import "movies-api/internal/service"

type Handler struct {
	Genre *GenreHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		Genre: NewGenreHandler(s.GenreService),
	}
}
