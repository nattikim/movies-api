package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"movies-api/internal/model"
	"strings"
)

// Concrete implementation
type MovieRepository struct {
	db *sql.DB
}

// NewMovieRepository creates a MovieRepository and injects the database dependency.
func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{
		db: db,
	}
}

// CreateMovie creates movie and saves db validated movie request
func (r *MovieRepository) Create(ctx context.Context, movie model.Movie) (int, error) {
	query := `
        INSERT INTO movies (title, release_year, duration)
        VALUES (?, ?, ?)
    `

	result, err := r.db.ExecContext(
		ctx,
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
func (r *MovieRepository) GetByID(ctx context.Context, id int) (model.Movie, error) {
	query := `
		SELECT id, title, release_year, duration
		FROM movies
		WHERE id = ?
	`

	var movie model.Movie

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseYear,
		&movie.Duration,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Movie{}, model.ErrNotFound
	}

	if err != nil {
		return model.Movie{}, fmt.Errorf("get movie by id: %w", err)
	}

	return movie, nil
}

func (r *MovieRepository) Update(ctx context.Context, id int, movie model.Movie) error {
	result, err := r.db.ExecContext(ctx, `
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
		return fmt.Errorf("%w: movie with id %d", model.ErrNotFound, id)
	}

	return nil
}

// UpdateMovieGenres deletes movies existing genres and adds provided genres
func (r *MovieRepository) UpdateMovieGenres(ctx context.Context, movieID int, genreIDs []int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		DELETE FROM movie_genres
		WHERE movie_id = ?
	`, movieID)
	if err != nil {
		return err
	}

	for _, genreID := range genreIDs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO movie_genres (movie_id, genre_id)
			VALUES (?, ?)
		`, movieID, genreID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return fmt.Errorf("%w same genre id's provided in genres ", model.ErrConflict)
			}
			return err
		}
	}

	return tx.Commit()
}

// UpdateMovieActors deletes movies existing actors and adds provided actors
func (r *MovieRepository) UpdateMovieActors(ctx context.Context, movieID int, actorIDs []int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		DELETE FROM movie_actors
		WHERE movie_id = ?
	`, movieID)
	if err != nil {
		return err
	}

	for _, actorID := range actorIDs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO movie_actors (movie_id, actor_id)
			VALUES (?, ?)
		`, movieID, actorID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return fmt.Errorf("%w same actor id's provided in actors ", model.ErrConflict)
			}
			return err
		}
	}
	return tx.Commit()
}

// DeleteMovie deletes existing movie or throws
func (r *MovieRepository) Delete(ctx context.Context, id int) error {
	// transaction is letting us execute all that queries
	// or rollback all actions if an error accures it takes back all actions
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM movie_genres
		WHERE movie_id = ?
	`, id); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM movie_actors
		WHERE movie_id = ?
	`, id); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `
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
		return fmt.Errorf("%w: movie with id %d", model.ErrNotFound, id)
	}

	return tx.Commit()
}

// AddActorsToMovie adds genre to movie genre must be checked in service
func (r *MovieRepository) AddActorsToMovie(ctx context.Context, movieID int, actorIDs []int) error {
	//  added transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, actorID := range actorIDs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO movie_actors (movie_id, actor_id)
			VALUES (?, ?)
		`, movieID, actorID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return fmt.Errorf("%w: actor %d is already assigned to movie %d or dublicated id is provided", model.ErrConflict, actorID, movieID)
			}
			return err
		}
	}

	return tx.Commit()
}

// AddGenresToMovie adds genre to movie genre must be checked in service
func (r *MovieRepository) AddGenresToMovie(ctx context.Context, movieID int, genreIDs []int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, genreID := range genreIDs {
		_, err := tx.ExecContext(ctx, `
					INSERT INTO movie_genres (movie_id, genre_id)
					VALUES (?, ?)
				`, movieID, genreID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return fmt.Errorf("%w: genre %d is already assigned to movie %d or dublicated id is provided", model.ErrConflict, genreID, movieID)
			}
			return err
		}
	}
	return tx.Commit()
}
func (r *MovieRepository) GetList(ctx context.Context, filter model.MovieFilter) ([]model.Movie, error) {
	query := `
		SELECT DISTINCT
			m.id,
			m.title,
			m.release_year,
			m.duration
		FROM movies m
	`

	args := make([]any, 0)

	if filter.GenreID != nil {
		query += `
			JOIN movie_genres mg ON mg.movie_id = m.id
		`
	}

	if filter.ActorID != nil {
		query += `
			JOIN movie_actors ma ON ma.movie_id = m.id
		`
	}

	query += ` WHERE 1 = 1 `

	if filter.GenreID != nil {
		query += ` AND mg.genre_id = ?`
		args = append(args, *filter.GenreID)
	}

	if filter.Year != nil {
		query += ` AND m.release_year = ?`
		args = append(args, *filter.Year)
	}

	if filter.ActorID != nil {
		query += ` AND ma.actor_id = ?`
		args = append(args, *filter.ActorID)
	}

	query += ` ORDER BY m.id`

	if filter.PageSize == nil && filter.Page != nil {
		return nil, fmt.Errorf("%w: page parameter requires size parameter", model.ErrInvalidInput)
	}

	if filter.PageSize != nil {
		page := 0

		if filter.Page != nil {
			page = *filter.Page
		}
		// 	offset here means How many rows should SQL skip before it starts returning results .
		// 	if page is zero , there is no skip and bringing from first row data
		offset := page * *filter.PageSize

		query += ` LIMIT ? OFFSET ?`
		args = append(args, *filter.PageSize, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query movie list: %w", err)
	}
	defer rows.Close()

	movies := make([]model.Movie, 0)

	for rows.Next() {
		var movie model.Movie

		if err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseYear,
			&movie.Duration,
		); err != nil {
			return nil, fmt.Errorf("scan movie: %w", err)
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movies: %w", err)
	}

	return movies, nil
}

func (r *MovieRepository) SearchByTitle(ctx context.Context, title string) ([]model.Movie, error) {
	query := `
		SELECT id, title, release_year, duration
		FROM movies
		WHERE LOWER(title) LIKE '%' || LOWER(?) || '%'
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query, title)
	if err != nil {
		return nil, fmt.Errorf("search movies: %w", err)
	}
	defer rows.Close()

	movies := make([]model.Movie, 0)

	for rows.Next() {
		var movie model.Movie

		if err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseYear,
			&movie.Duration,
		); err != nil {
			return nil, fmt.Errorf("scan movie: %w", err)
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return movies, nil
}

func (r *MovieRepository) GetActorsByMovieID(ctx context.Context, movieID int) ([]model.Actor, error) {
	query := `
		SELECT a.id, a.name, a.birth_date
		FROM actors a
		JOIN movie_actors ma ON ma.actor_id = a.id
		WHERE ma.movie_id = ?
		ORDER BY a.id
	`

	rows, err := r.db.QueryContext(ctx, query, movieID)
	if err != nil {
		return nil, fmt.Errorf("query movie actors: %w", err)
	}
	defer rows.Close()

	actors := make([]model.Actor, 0)

	for rows.Next() {
		var actor model.Actor

		if err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		); err != nil {
			return nil, fmt.Errorf("scan actor: %w", err)
		}

		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate actors: %w", err)
	}

	return actors, nil
}
func (r *MovieRepository) GetActorIDsByMovieID(ctx context.Context, movieID int) ([]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT actor_id
		FROM movie_actors
		WHERE movie_id = ?
		ORDER BY actor_id
	`, movieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actorIDs := make([]int, 0)

	for rows.Next() {
		var actorID int

		if err := rows.Scan(&actorID); err != nil {
			return nil, err
		}

		actorIDs = append(actorIDs, actorID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actorIDs, nil
}
func (r *MovieRepository) GetGenreIDsByMovieID(
	ctx context.Context,
	movieID int,
) ([]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT genre_id
		FROM movie_genres
		WHERE movie_id = ?
		ORDER BY genre_id
	`, movieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	genreIDs := make([]int, 0)

	for rows.Next() {
		var genreID int

		if err := rows.Scan(&genreID); err != nil {
			return nil, err
		}

		genreIDs = append(genreIDs, genreID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return genreIDs, nil
}
