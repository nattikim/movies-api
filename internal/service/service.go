package service

import "movies-api/internal/repository"

type Service struct {
	GenreService *GenreService
	MovieService *MovieService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		GenreService: NewGenreService(repo.GenreRepo),
		MovieService: NewMovieService(repo.MovieRepo),
	}
}
