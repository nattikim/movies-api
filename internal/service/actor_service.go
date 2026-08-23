package service

import (
	"context"
	"fmt"
	"movies-api/internal/model"
	"movies-api/internal/repository"
	"strings"
	"time"
)

type ActorService struct {
	actorRepo *repository.ActorRepository
}

func NewActorService(actorRepo *repository.ActorRepository) *ActorService {
	return &ActorService{actorRepo: actorRepo}
}

func (s *ActorService) Create(ctx context.Context, req model.CreateActor) (*model.Actor, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: actor name cannot be empty", model.ErrInvalidInput)
	}

	birthDate := strings.TrimSpace(req.BirthDate)
	if birthDate == "" {
		return nil, fmt.Errorf("%w: birth date cannot be empty", model.ErrInvalidInput)
	}

	parsedDate, err := time.Parse("2006-01-02", birthDate)
	if err != nil {
		return nil, fmt.Errorf("%w '%s': birth date must be in ISO 8601 format (YYYY-MM-DD)", model.ErrInvalidInput, birthDate)
	}
	if parsedDate.After(time.Now()) {
		return nil, fmt.Errorf("%w '%s': birth date cannot be in the future", model.ErrInvalidInput, birthDate)
	}

	id, err := s.actorRepo.Create(ctx, model.CreateActor{Name: name, BirthDate: birthDate})
	if err != nil {
		return nil, err
	}

	return &model.Actor{
		ID:        id,
		Name:      name,
		BirthDate: birthDate,
	}, nil
}

func (s *ActorService) GetByID(ctx context.Context, id int) (*model.Actor, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be a positive integer", model.ErrInvalidInput)
	}

	actor, err := s.actorRepo.GetByID(ctx, id)
  if err != nil {
		return nil, err
	}
  
  return actor, nil
}

func (s *ActorService) GetAll(ctx context.Context) ([]model.Actor, error) {
	actors, err := s.actorRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return actors, nil
}
