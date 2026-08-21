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

func (s *GenreService) GetAll(ctx context.Context) ([]model.Genre, error) {
	genres, err := s.genreRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return genres, nil
}
