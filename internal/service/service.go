package service

import "movies-api/internal/repository"

type Service struct {
	GenreService *GenreService
	ActorService *ActorService
	MovieService *MovieService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		GenreService: NewGenreService(repo.GenreRepo),
		ActorService: NewActorService(repo.ActorRepo),
		MovieService: NewMovieService(repo.MovieRepo),
	}
}
