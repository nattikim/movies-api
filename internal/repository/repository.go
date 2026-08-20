package repository

import "database/sql"

type Repository struct {
	MovieRepo *MovieRepository
	GenreRepo *GenreRepository
	ActorRepo *ActorRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		MovieRepo: NewMovieRepository(db),
		GenreRepo: NewGenreRepository(db),
		ActorRepo: NewActorRepository(db),
	}
}
