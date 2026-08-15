package repository

import (
	"database/sql"
	"movies-api/internal/model"
)

type MovieRepository interface {
	CreateMovie(movie model.MovieRequest) (int, error)
	GetMovieByID(id int) (model.Movie, error)
	GetAllMovies() ([]model.Movie, error)

	// AddGenresToMovie(movieID int, genreIDs []int) error
	// AddActorsToMovie(movieID int, actorIDs []int) error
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
