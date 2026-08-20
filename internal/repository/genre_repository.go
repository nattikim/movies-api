package repository

import (
	"context"
	"database/sql"
	"fmt"
	"movies-api/internal/model"
)

// TODO: move this to errors

// type GenreRepository interface {
// 	CreateGenre(genre model.GenreRequest) (int, error)
// 	GetGenreByID(id int) (model.Genre, error)
// 	GetAllGenres() ([]model.Genre, error)
// 	UpdateGenre(id int, name *string) error
// 	DeleteGenre(id int) error
// 	IsGenreInUse(id int) (bool, error)
// }

type GenreRepository struct {
	db *sql.DB
}

// NewGenreRepository creates a GenreRepository and injects the database dependency.
func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{
		db: db,
	}
}

// CreateGenre creates genre and saves db validated genre request
func (r *GenreRepository) Create(ctx context.Context, name string) (int, error) {
	query := `INSERT INTO genres (name) VALUES (?)`
	result, err := r.db.ExecContext(ctx, query, name)
	if err != nil {
		return 0, fmt.Errorf("insert genre: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	return int(id), nil
}

// GetGenreByID get existing genre by ID
func (r *GenreRepository) GetByID(ctx context.Context, id int) (*model.Genre, error) {
	query := `SELECT id, name FROM genres WHERE id = ?`
	var genre model.Genre

	err := r.db.QueryRowContext(ctx, query, id).Scan(&genre.ID, &genre.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("query genre: %w", err)
	}

	return &genre, nil
}

// GetAllGenres brings all genre entities from db
func (r *GenreRepository) GetAll(ctx context.Context) ([]model.Genre, error) {
	query := `
		SELECT id, name FROM genres
	`
	rows, err := r.db.QueryContext(ctx, query)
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
func (r *GenreRepository) Update(ctx context.Context, id int, name *string) error {
	if name == nil {
		return nil
	}
	result, err := r.db.ExecContext(ctx, `
        UPDATE genres
        SET name = ?
        WHERE id = ?
    `, *name, id)
	// todo: check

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
func (r *GenreRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `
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
func (r *GenreRepository) IsInUse(ctx context.Context, id int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM movie_genres
			WHERE genre_id = ?
		)
	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
