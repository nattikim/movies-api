package repository

import (
	"database/sql"
	"fmt"
	"movies-api/internal/model"
)

// TODO: move this to errors

type GenreRepository interface {
	CreateGenre(genre model.GenreRequest) (int, error)
	GetGenreByID(id int) (model.Genre, error)
	GetAllGenres() ([]model.Genre, error)
	UpdateGenre(id int, name *string) error
	DeleteGenre(id int) error
	IsGenreInUse(id int) (bool, error)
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

// UpdateGenre updates existing entity
// TODO: related movies handler
func (r *genreRepository) UpdateGenre(id int, name *string) error {
	if name == nil {
		return nil
	}
	result, err := r.db.Exec(`
        UPDATE genres
        SET name = ?
        WHERE id = ?
    `, *name, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("genre Entity not found with %d id to update", id)
	}

	return nil
}

// DeleteGenre deletes existing entity or throws error
// TODO: related movies
func (r *genreRepository) DeleteGenre(id int) error {
	result, err := r.db.Exec(`
        DELETE FROM genres
        WHERE id = ?
    `, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("genre Entity not found with %d id to delete", id)
	}

	return nil
}

// IsGenreInUse is going to be called by service when a delete request come
func (r *genreRepository) IsGenreInUse(id int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM movie_genres
			WHERE genre_id = ?
		)
	`

	var exists bool

	err := r.db.QueryRow(query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
