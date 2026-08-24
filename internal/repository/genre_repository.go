package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"movies-api/internal/model"
)

type GenreRepository struct {
	db *sql.DB
}

// NewGenreRepository creates a GenreRepository and injects the database dependency.
func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{
		db: db,
	}
}

// Create adds new genre to the database. It returns assigned ID of the genre.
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

// GetByID get existing genre by ID
func (r *GenreRepository) GetByID(ctx context.Context, id int) (*model.Genre, error) {
	query := `SELECT id, name FROM genres WHERE id = ?`
	var genre model.Genre

	err := r.db.QueryRowContext(ctx, query, id).Scan(&genre.ID, &genre.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("query genre: %w", err)
	}

	return &genre, nil
}

// GetAll returns all genre entities in ascending order by ID
func (r *GenreRepository) GetAll(ctx context.Context) ([]model.Genre, error) {
	query := `SELECT id, name FROM genres ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query all genres: %w", err)
	}
	defer rows.Close()

	genres := make([]model.Genre, 0)

	for rows.Next() {
		var genre model.Genre

		err := rows.Scan(
			&genre.ID,
			&genre.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("scan genre row: %w", err)
		}

		genres = append(genres, genre)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return genres, nil
}

// Update updates existing genre entity
func (r *GenreRepository) Update(ctx context.Context, id int, name string) error {
	result, err := r.db.ExecContext(ctx, `
        UPDATE genres
        SET name = ?
        WHERE id = ?
    `, name, id)
	if err != nil {
		return fmt.Errorf("update genre: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return nil
}

// Delete deletes existing genre entity or returns ErrNotFound
func (r *GenreRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
        DELETE FROM movie_genres
        WHERE genre_id = ?
    `, id); err != nil {
		return fmt.Errorf("delete genre relations: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
        DELETE FROM genres
        WHERE id = ?
    `, id)
	if err != nil {
		return fmt.Errorf("delete genre: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return tx.Commit()
}

// IsInUse checks if the genre is in use by any movie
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
