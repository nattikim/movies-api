package service

import "movies-api/internal/repository"

type Service struct {
	GenreService *GenreService
	ActorService *ActorService
	MovieService *MovieService
}

func NewService(repo *repository.Repository) *Service {
	genreService := NewGenreService(repo.GenreRepo)
	actorService := NewActorService(repo.ActorRepo)

	movieService := NewMovieService(
		repo.MovieRepo,
		genreService,
		actorService,
	)

	return &Service{
		GenreService: genreService,
		ActorService: actorService,
		MovieService: movieService,
	}
}
