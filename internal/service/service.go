package service

import "movies-api/internal/repository"

type Service struct {
	GenreService *GenreService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		GenreService: NewGenreService(repo.GenreRepo),
	}
}
