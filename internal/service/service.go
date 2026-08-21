package service

import "movies-api/internal/repository"

type Service struct {
	GenreService *GenreService
	ActorService *ActorService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		GenreService: NewGenreService(repo.GenreRepo),
		ActorService: NewActorService(repo.ActorRepo),
	}
}
