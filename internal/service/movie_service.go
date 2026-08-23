package service

import (
	"context"
	"fmt"
	"strings"

	"movies-api/internal/model"
	"movies-api/internal/repository"
)

type MovieService struct {
	movieRepo *repository.MovieRepository
}

func NewMovieService(movieRepo *repository.MovieRepository) *MovieService {
	return &MovieService{movieRepo: movieRepo}
}

func (s *MovieService) Create(ctx context.Context, req model.CreateMovie) (*model.Movie, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title name cannot be empty", model.ErrInvalidInput)
	}
	req.Title = title
	releaseYear := req.ReleaseYear
	if releaseYear < 1900 {
		return nil, fmt.Errorf("%w: release year  cannot be earlier than 1900", model.ErrInvalidInput)
	}
	duration := req.Duration
	if duration < 1 {
		return nil, fmt.Errorf("%w: duration  cannot be smaller than 1", model.ErrInvalidInput)
	}
	id, err := s.movieRepo.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.Movie{
		ID:          id,
		Title:       title,
		ReleaseYear: releaseYear,
		Duration:    duration,
	}, nil
}
func (s *MovieService) GetAll(ctx context.Context) ([]model.Movie, error) {
	response, err := s.movieRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (s *MovieService) GetAllWithPage(ctx context.Context, page int, pageSize int) ([]model.Movie, error) {
	offset := (page - 1) * pageSize
	// page 2 pageSize 10 offset is 9*1 = 9
	return s.movieRepo.GetAllWithPage(
		ctx,
		pageSize,
		offset,
	)
}

func (s *MovieService) Delete(ctx context.Context, id int) error {

	return s.movieRepo.Delete(ctx, id)
}
func (s *MovieService) GetByID(ctx context.Context, id int) (*model.Movie, error) {
	if id < 1 {
		return nil, fmt.Errorf("%w: invalid movie id", model.ErrInvalidInput)
	}

	movie, err := s.movieRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &movie, nil
}

func (s *MovieService) Update(ctx context.Context, id int, req model.UpdateMovieRequest) (*model.Movie, error) {
	movie, err := s.movieRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title == nil && req.Duration == nil && req.ReleaseYear == nil {
		return nil, model.ErrInvalidInput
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
			return nil, fmt.Errorf(
				"%w: release year cannot be earlier than 1900",
				model.ErrInvalidInput,
			)
		}

		movie.ReleaseYear = *req.ReleaseYear
	}

	if req.Duration != nil {
		if *req.Duration < 1 {
			return nil, fmt.Errorf(
				"%w: duration cannot be smaller than 1",
				model.ErrInvalidInput,
			)
		}

		movie.Duration = *req.Duration
	}

	err = s.movieRepo.Update(ctx, id, model.CreateMovie{
		Title:       movie.Title,
		ReleaseYear: movie.ReleaseYear,
		Duration:    movie.Duration,
	})
	if err != nil {
		return nil, err
	}
	return &movie, nil
}
