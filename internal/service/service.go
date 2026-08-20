package service

import "movies-api/internal/repository"

type Service struct {
	Genre *GenreService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		Genre: NewGenreService(repo.GenreRepo),
	}
}
