package service

import (
	"context"
	"fmt"
	"strings"

	"movies-api/internal/model"
	"movies-api/internal/repository"
)

// MovieService orchestrates business logic, validation, and relational integrity for movies.
type MovieService struct {
	movieRepo    *repository.MovieRepository
	genreService *GenreService
	actorService *ActorService
}

// NewMovieService creates a new MovieService with repository and dependent service dependencies.
func NewMovieService(movieRepo *repository.MovieRepository, genreService *GenreService, actorService *ActorService) *MovieService {
	return &MovieService{
		movieRepo:    movieRepo,
		genreService: genreService,
		actorService: actorService,
	}
}

// Create validates required fields, verifies that specified actor and genre IDs exist,
// and creates a new movie with its relational associations.
func (s *MovieService) Create(ctx context.Context, req model.CreateMovie) (*model.MovieResponse, error) {
	if req.Title == nil && req.Duration == nil && req.ReleaseYear == nil {
		return nil, fmt.Errorf("%w: title,releaseYear and duration are required", model.ErrInvalidInput)
	}
	if req.Title == nil {
		return nil, fmt.Errorf("%w: title is required", model.ErrInvalidInput)
	}

	if req.ReleaseYear == nil {
		return nil, fmt.Errorf("%w: releaseYear is required", model.ErrInvalidInput)
	}

	if req.Duration == nil {
		return nil, fmt.Errorf("%w: duration is required", model.ErrInvalidInput)
	}

	title := strings.TrimSpace(*req.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title cannot be empty", model.ErrInvalidInput)
	}

	releaseYear := *req.ReleaseYear
	if releaseYear < 1900 {
		return nil, fmt.Errorf("%w: invalid release year", model.ErrInvalidInput)
	}

	duration := *req.Duration
	if duration < 1 {
		return nil, fmt.Errorf("%w: invalid duration", model.ErrInvalidInput)
	}
	for _, actorID := range req.ActorIDs {
		if actorID < 1 {
			return nil, fmt.Errorf("%w: actor id must be positive", model.ErrInvalidInput)
		}
		if _, err := s.actorService.GetByID(ctx, actorID); err != nil {
			return nil, fmt.Errorf("%w: actor with id %d does not exist", model.ErrNotFound, actorID)
		}
	}
	for _, genreID := range req.GenreIDs {
		if genreID < 1 {
			return nil, fmt.Errorf("%w: genre id must be positive", model.ErrInvalidInput)
		}
		if _, err := s.genreService.GetByID(ctx, genreID); err != nil {
			return nil, fmt.Errorf("%w: genre with id %d does not exist", model.ErrNotFound, genreID)
		}
	}
	movie := model.Movie{
		Title:       title,
		ReleaseYear: releaseYear,
		Duration:    duration,
	}

	id, err := s.movieRepo.Create(ctx, movie)
	if err != nil {
		return nil, err
	}
	if len(req.ActorIDs) > 0 {
		if err := s.movieRepo.AddActorsToMovie(ctx, id, req.ActorIDs); err != nil {
			return nil, err
		}
	}

	if len(req.GenreIDs) > 0 {
		if err := s.movieRepo.AddGenresToMovie(ctx, id, req.GenreIDs); err != nil {
			return nil, err
		}
	}
	return s.GetByID(ctx, id)
}

// Delete removes a movie and its join table associations from the database.
func (s *MovieService) Delete(ctx context.Context, id int) error {
	return s.movieRepo.Delete(ctx, id)
}

// GetByID retrieves a movie by ID and populates its associated actor and genre ID arrays.
func (s *MovieService) GetByID(ctx context.Context, id int) (*model.MovieResponse, error) {
	movie, err := s.movieRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	actorIDs, err := s.movieRepo.GetActorIDsByMovieID(ctx, id)
	if err != nil {
		return nil, err
	}
	genreIDs, err := s.movieRepo.GetGenreIDsByMovieID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &model.MovieResponse{
		ID:          movie.ID,
		Title:       movie.Title,
		ReleaseYear: movie.ReleaseYear,
		Duration:    movie.Duration,
		ActorIDs:    actorIDs,
		GenreIDs:    genreIDs,
	}, nil
}

// Update partially updates movie attributes and replaces actor/genre relations if provided.
func (s *MovieService) Update(ctx context.Context, id int, req model.UpdateMovieRequest) (*model.MovieResponse, error) {
	movie, err := s.movieRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title == nil && req.Duration == nil && req.ReleaseYear == nil && req.ActorIDs == nil && req.GenreIDs == nil {
		return nil, fmt.Errorf("%w: at least one field is required", model.ErrInvalidInput)
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, fmt.Errorf("%w: title cannot be empty", model.ErrInvalidInput)
		}
		movie.Title = title
	}

	if req.ReleaseYear != nil {
		if *req.ReleaseYear < 1900 {
			return nil, fmt.Errorf("%w: release year cannot be earlier than 1900", model.ErrInvalidInput)
		}
		movie.ReleaseYear = *req.ReleaseYear
	}

	if req.Duration != nil {
		if *req.Duration < 1 {
			return nil, fmt.Errorf("%w: duration cannot be smaller than 1", model.ErrInvalidInput)
		}
		movie.Duration = *req.Duration
	}
	if req.ActorIDs != nil {
		for _, actorID := range *req.ActorIDs {
			if actorID < 1 {
				return nil, fmt.Errorf("%w: actor id must be positive", model.ErrInvalidInput)
			}

			if _, err := s.actorService.GetByID(ctx, actorID); err != nil {
				return nil, err
			}
		}
	}
	if req.GenreIDs != nil {
		for _, genreID := range *req.GenreIDs {
			if genreID < 1 {
				return nil, fmt.Errorf("%w: genre id must be positive", model.ErrInvalidInput)
			}

			if _, err := s.genreService.GetByID(ctx, genreID); err != nil {
				return nil, err
			}
		}
	}
	err = s.movieRepo.Update(ctx, id, model.Movie{
		Title:       movie.Title,
		ReleaseYear: movie.ReleaseYear,
		Duration:    movie.Duration,
	})
	if req.ActorIDs != nil {
		if err := s.movieRepo.UpdateMovieActors(ctx, id, *req.ActorIDs); err != nil {
			return nil, err
		}
	}

	if req.GenreIDs != nil {
		if err := s.movieRepo.UpdateMovieGenres(ctx, id, *req.GenreIDs); err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	// this is saving us from lots of boilerplate code
	return s.GetByID(ctx, id)
}

// AddGenres links one or more existing genres to the movie.
func (s *MovieService) AddGenres(ctx context.Context, movieID int, genreIDs []int) error {
	// Make sure the movie exists.
	_, err := s.movieRepo.GetByID(ctx, movieID)
	if err != nil {
		return fmt.Errorf("%w: movie with id %d is not exist", err, movieID)
	}
	if len(genreIDs) == 0 {
		return fmt.Errorf("%w: at least one genre id is required", model.ErrInvalidInput)
	}
	// Make sure every genre exists.
	for _, genreID := range genreIDs {
		if genreID < 1 {
			return fmt.Errorf("%w: genre id must be a positive number", model.ErrInvalidInput)
		}
		_, err := s.genreService.GetByID(ctx, genreID)
		if err != nil {
			return fmt.Errorf("%w: genre with %d id is not found", model.ErrNotFound, genreID)
		}
	}

	return s.movieRepo.AddGenresToMovie(ctx, movieID, genreIDs)
}

// AddActors links one or more existing actors to the movie.
func (s *MovieService) AddActors(ctx context.Context, movieID int, actorIDs []int) error {
	if len(actorIDs) == 0 {
		return fmt.Errorf("%w: at least one actor id is required", model.ErrInvalidInput)
	}

	// Check movie exists
	if _, err := s.movieRepo.GetByID(ctx, movieID); err != nil {
		return fmt.Errorf("%w: movie with id %d does not exist", err, movieID)
	}

	// Check every actor exists
	for _, actorID := range actorIDs {
		if actorID < 1 {
			return fmt.Errorf("%w: actor id must be a positive number", model.ErrInvalidInput)
		}

		if _, err := s.actorService.GetByID(ctx, actorID); err != nil {
			return fmt.Errorf("%w: actor with %d id is not found", model.ErrInvalidInput, actorID)
		}
	}

	return s.movieRepo.AddActorsToMovie(ctx, movieID, actorIDs)
}

// GetActors retrieves all actor records starring in the given movie.
func (s *MovieService) GetActors(ctx context.Context, movieID int) ([]model.Actor, error) {
	if _, err := s.movieRepo.GetByID(ctx, movieID); err != nil {
		return nil, err
	}

	return s.movieRepo.GetActorsByMovieID(ctx, movieID)
}

// GetList retrieves movies matching optional genre, actor, year filters and pagination.
func (s *MovieService) GetList(ctx context.Context, filter model.MovieFilter) ([]model.MovieResponse, error) {
	if filter.GenreID != nil {
		if _, err := s.genreService.GetByID(ctx, *filter.GenreID); err != nil {
			return nil, err
		}
	}
	if filter.ActorID != nil {
		if _, err := s.actorService.GetByID(ctx, *filter.ActorID); err != nil {
			return nil, err
		}
	}

	movies, err := s.movieRepo.GetList(ctx, filter)
	if err != nil {
		return nil, err
	}

	response := make([]model.MovieResponse, 0, len(movies))

	for _, movie := range movies {
		actorIDs, err := s.movieRepo.GetActorIDsByMovieID(ctx, movie.ID)
		if err != nil {
			return nil, err
		}

		genreIDs, err := s.movieRepo.GetGenreIDsByMovieID(ctx, movie.ID)
		if err != nil {
			return nil, err
		}

		response = append(response, model.MovieResponse{
			ID:          movie.ID,
			Title:       movie.Title,
			ReleaseYear: movie.ReleaseYear,
			Duration:    movie.Duration,
			ActorIDs:    actorIDs,
			GenreIDs:    genreIDs,
		})
	}
	return response, nil
}

// SearchByTitle performs a case-insensitive partial substring search for movies by title.
func (s *MovieService) SearchByTitle(ctx context.Context, title string) ([]model.MovieResponse, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("%w: title query parameter cannot be empty", model.ErrInvalidInput)
	}
	movies, err := s.movieRepo.SearchByTitle(ctx, title)
	if err != nil {
		return nil, err
	}
	response := make([]model.MovieResponse, 0)
	for _, movie := range movies {
		movieResponse, err := s.GetByID(ctx, movie.ID)
		if err != nil {
			return nil, err
		}
		response = append(response, *movieResponse)
	}

	return response, nil
}
