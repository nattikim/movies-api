package repository

import (
	"context"
	"database/sql"
	"fmt"

	"movies-api/internal/model"
)

type GenreRepository struct {
	db *sql.DB
}

func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{db: db}
}

func (r *GenreRepository) Create(ctx context.Context, name string) (int, error) {
	query := `INSERT INTO genres (name) VALUES (?)`
	result, err := r.db.ExecContext(ctx, query, name)
	if err != nil {
		return 0, fmt.Errorf("insert genre: %w", err)
	}

	id, err := result.LastInsertId() // TODO: should we keep int64?
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	return int(id), nil
}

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
