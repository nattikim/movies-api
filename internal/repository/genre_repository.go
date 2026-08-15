package repository

import (
	"database/sql"
	"movies-api/internal/model"
)

type GenreRepository interface {
	CreateGenre(genre model.GenreRequest) (int, error)
	GetGenreByID(id int) (model.Genre, error)
	GetAllGenres() ([]model.Genre, error)
}

// Concrete implementation
type genreRepository struct {
	db *sql.DB
}

// NewGenreRepository creates a GenreRepository and injects the database dependency.
func NewGenreRepository(db *sql.DB) GenreRepository {
	return &genreRepository{
		db: db,
	}
}

// CreateGenre creates genre and saves db validated genre request
func (r *genreRepository) CreateGenre(genre model.GenreRequest) (int, error) {
	query := `
        INSERT INTO genres (name)
        VALUES (?)
    `

	result, err := r.db.Exec(query, genre.Name)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// GetGenreByID get existing genre by ID
func (r *genreRepository) GetGenreByID(id int) (model.Genre, error) {
	query := `
		SELECT id, name
		FROM genres
		WHERE id = ?
	`

	var genre model.Genre

	err := r.db.QueryRow(query, id).Scan(
		&genre.ID,
		&genre.Name,
	)
	if err != nil {
		return model.Genre{}, err
	}

	return genre, nil
}

// GetAllGenres brings all genre entities from db
func (r *genreRepository) GetAllGenres() ([]model.Genre, error) {
	query := `
		SELECT id, name FROM genres
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []model.Genre

	for rows.Next() {
		var genre model.Genre

		err := rows.Scan(
			&genre.ID,
			&genre.Name,
		)
		if err != nil {
			return nil, err
		}

		genres = append(genres, genre)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return genres, nil
}
