package repository

import (
	"database/sql"
	"fmt"
	"movies-api/internal/model"
)

type MovieRepository interface {
	CreateMovie(movie model.MovieRequest) (int, error)
	GetMovieByID(id int) (model.Movie, error)
	GetAllMovies() ([]model.Movie, error)
	UpdateMovie(id int, movie model.MovieRequest) error
	DeleteMovie(id int) error
	AddGenresToMovie(movieID int, genreIDs []int) error
	AddActorsToMovie(movieID int, actorIDs []int) error
}

// Concrete implementation
type movieRepository struct {
	db *sql.DB
}

// NewMovieRepository creates a MovieRepository and injects the database dependency.
func NewMovieRepository(db *sql.DB) MovieRepository {
	return &movieRepository{
		db: db,
	}
}

// CreateMovie creates movie and saves db validated movie request
func (r *movieRepository) CreateMovie(movie model.MovieRequest) (int, error) {
	query := `
        INSERT INTO movies (title, release_year, duration)
        VALUES (?, ?, ?)
    `

	result, err := r.db.Exec(
		query,
		movie.Title,
		movie.ReleaseYear,
		movie.Duration,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// GetMovieByID get existing movie by ID
func (r *movieRepository) GetMovieByID(id int) (model.Movie, error) {
	query := `
		SELECT id, title, release_year, duration
		FROM movies
		WHERE id = ?
	`

	var movie model.Movie

	err := r.db.QueryRow(query, id).Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseYear,
		&movie.Duration,
	)
	if err != nil {
		return model.Movie{}, err
	}

	return movie, nil
}

// GetAllMovies brings all movie entities from db
// todo: pagination will be added
func (r *movieRepository) GetAllMovies() ([]model.Movie, error) {
	query := `
		SELECT id, title, release_year, duration
		FROM movies
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []model.Movie

	for rows.Next() {
		var movie model.Movie

		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseYear,
			&movie.Duration,
		)
		if err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}
func (r *movieRepository) UpdateMovie(id int, movie model.MovieRequest) error {
	result, err := r.db.Exec(`
		UPDATE movies
		SET title = ?, release_year = ?, duration = ?
		WHERE id = ?
	`,
		movie.Title,
		movie.ReleaseYear,
		movie.Duration,
		id,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("movie Entity not found with %d id to update", id)
	}

	return nil
}

// DeleteMovie deletes existing movie or throws
func (r *movieRepository) DeleteMovie(id int) error {
	// transaction is letting us execute all that queries
	// or rollback all actions if an error accures it takes back all actions
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if _, err := tx.Exec(`
		DELETE FROM movie_genres
		WHERE movie_id = ?
	`, id); err != nil {
		return err
	}

	if _, err := tx.Exec(`
		DELETE FROM movie_actors
		WHERE movie_id = ?
	`, id); err != nil {
		return err
	}

	result, err := tx.Exec(`
		DELETE FROM movies
		WHERE id = ?
	`, id)
	if err != nil {
		return err
	}
	// TODO : we should carry this check to service
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("movie with id %d not found", id)
	}

	return tx.Commit()
}

// AddActorsToMovie adds genre to movie genre must be checked in service
func (r *movieRepository) AddActorsToMovie(movieID int, actorIDs []int) error {
	for _, actorID := range actorIDs {
		_, err := r.db.Exec(`
			INSERT INTO movie_actors (movie_id, actor_id)
			VALUES (?, ?)
		`, movieID, actorID)

		if err != nil {
			return err
		}
	}

	return nil
}

// AddGenresToMovie adds genre to movie genre must be checked in service
func (r *movieRepository) AddGenresToMovie(movieID int, genreIDs []int) error {
	for _, genreID := range genreIDs {
		_, err := r.db.Exec(`
			INSERT INTO movie_genres (movie_id, genre_id)
			VALUES (?, ?)
		`, movieID, genreID)

		if err != nil {
			return err
		}
	}

	return nil
}
