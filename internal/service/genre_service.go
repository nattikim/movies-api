package service

import (
	"context"
	"fmt"
	"strings"

	"movies-api/internal/model"
	"movies-api/internal/repository"
)

type GenreService struct {
	genreRepo *repository.GenreRepository
}

func NewGenreService(genreRepo *repository.GenreRepository) *GenreService {
	return &GenreService{genreRepo: genreRepo}
}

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

func (s *GenreService) GetAll(ctx context.Context) ([]model.Genre, error) {
	genres, err := s.genreRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return genres, nil
}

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
