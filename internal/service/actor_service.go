package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"movies-api/internal/model"
	"movies-api/internal/repository"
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

	birthDate, err := parseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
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

func (s *ActorService) GetAll(ctx context.Context, nameFilter string) ([]model.Actor, error) {
	actors, err := s.actorRepo.GetAll(ctx, nameFilter)
	if err != nil {
		return nil, err
	}

	return actors, nil
}

func (s *ActorService) Update(ctx context.Context, id int, req model.UpdateActor) (*model.Actor, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be a positive integer", model.ErrInvalidInput)
	}
	if req.Name == nil && req.BirthDate == nil {
		return nil, fmt.Errorf("%w: at least one field must be provided for update", model.ErrInvalidInput)
	}

	actor, err := s.actorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: actor name cannot be empty", model.ErrInvalidInput)
		}
		actor.Name = name
	}

	if req.BirthDate != nil {
		birthDate, err := parseBirthDate(*req.BirthDate)
		if err != nil {
			return nil, err
		}
		actor.BirthDate = birthDate
	}

	err = s.actorRepo.Update(ctx, id, model.CreateActor{
		Name:      actor.Name,
		BirthDate: actor.BirthDate,
	})
	if err != nil {
		return nil, err
	}

	return actor, nil
}

func (s *ActorService) Delete(ctx context.Context, id int, force bool) error {
	if id <= 0 {
		return fmt.Errorf("%w '%d': actor id must be a positive integer", model.ErrInvalidInput, id)
	}

	_, err := s.actorRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	inUse, err := s.actorRepo.IsInUse(ctx, id)
	if err != nil {
		return err
	}

	if inUse && !force {
		return fmt.Errorf("%w: actor is in use by movies, use ?force=true to delete", model.ErrConflict)
	}

	return s.actorRepo.Delete(ctx, id)
}

func parseBirthDate(birthDate string) (string, error) {
	birthDate = strings.TrimSpace(birthDate)
	if birthDate == "" {
		return "", fmt.Errorf("%w: birth date cannot be empty", model.ErrInvalidInput)
	}

	parsedDate, err := time.Parse("2006-01-02", birthDate)
	if err != nil {
		return "", fmt.Errorf("%w '%s': birth date must be in ISO 8601 format (YYYY-MM-DD)", model.ErrInvalidInput, birthDate)
	}
	if parsedDate.After(time.Now()) {
		return "", fmt.Errorf("%w '%s': birth date cannot be in the future", model.ErrInvalidInput, birthDate)
	}
	return birthDate, nil
}
