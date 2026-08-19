package repository

import "database/sql"

type Repository struct {
	GenreRepo *GenreRepository
	MovieRepo *MovieRepository
	ActorRepo *ActorRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		GenreRepo: NewGenreRepository(db),
		MovieRepo: NewMovieRepository(db),
		ActorRepo: NewActorRepository(db),
	}
}
