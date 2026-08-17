package repository

import "database/sql"

type Repository struct {
	Genre *GenreRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Genre: NewGenreRepository(db),
	}
}
