package service

import (
	"context"
	"fmt"
	"strings"

	"movies-api/internal/model"
	"movies-api/internal/repository"
)

// GenreService manages business logic and validation for genre entities.
type GenreService struct {
	genreRepo *repository.GenreRepository
}

// NewGenreService creates a new GenreService with repository dependency.
func NewGenreService(genreRepo *repository.GenreRepository) *GenreService {
	return &GenreService{genreRepo: genreRepo}
}

// Create validates that the genre name is non-empty and persists the new genre.
func (s *GenreService) Create(ctx context.Context, req model.CreateGenre) (*model.Genre, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: genre name cannot be empty", model.ErrInvalidInput)
	}

	id, err := s.genreRepo.Create(ctx, name)
	if err != nil {
		return nil, err
	}

	return &model.Genre{
		ID:   id,
		Name: name,
	}, nil
}

// GetByID validates the genre ID and retrieves the genre from the repository.
func (s *GenreService) GetByID(ctx context.Context, id int) (*model.Genre, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w '%d': genre id must be a positive integer", model.ErrInvalidInput, id)
	}

	genre, err := s.genreRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return genre, nil
}

// GetAll retrieves all genres from the repository.
func (s *GenreService) GetAll(ctx context.Context) ([]model.Genre, error) {
	genres, err := s.genreRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return genres, nil
}

// Update validates the genre ID and name, and updates the existing genre record.
func (s *GenreService) Update(ctx context.Context, id int, req model.UpdateGenre) (*model.Genre, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w '%d': genre id must be a positive integer", model.ErrInvalidInput, id)
	}
	if req.Name == nil {
		return nil, fmt.Errorf("%w: name is required for update", model.ErrInvalidInput)
	}

	name := strings.TrimSpace(*req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: genre name cannot be empty", model.ErrInvalidInput)
	}

	if err := s.genreRepo.Update(ctx, id, name); err != nil {
		return nil, err
	}

	return &model.Genre{
		ID:   id,
		Name: name,
	}, nil
}

// Delete checks whether the genre is in use before deleting. If in use and force is false,
// it returns ErrConflict. If force is true, it cascade deletes join table associations.
func (s *GenreService) Delete(ctx context.Context, id int, force bool) error {
	if id <= 0 {
		return fmt.Errorf("%w '%d': genre id must be a positive integer", model.ErrInvalidInput, id)
	}

	_, err := s.genreRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	inUse, err := s.genreRepo.IsInUse(ctx, id)
	if err != nil {
		return err
	}
	if inUse && !force {
		return fmt.Errorf("%w: genre is in use", model.ErrConflict)
	}

	return s.genreRepo.Delete(ctx, id)
}
