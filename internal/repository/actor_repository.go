package repository

import (
	"database/sql"
	"fmt"
	"movies-api/internal/model"
)

type ActorRepository interface {
	CreateActor(actor model.ActorRequest) (int, error)
	GetActorByID(id int) (model.Actor, error)
	GetAllActors() ([]model.Actor, error)
	UpdateActor(id int, actor model.ActorRequest) error
	DeleteActor(id int) error
	IsActorInUse(id int) (bool, error)
}

// Concrete implementation
type actorRepository struct {
	db *sql.DB
}

// NewActorRepository creates an ActorRepository and injects the database dependency.
func NewActorRepository(db *sql.DB) ActorRepository {
	return &actorRepository{
		db: db,
	}
}

// CreateActor creates an actor and saves it to the database.
func (r *actorRepository) CreateActor(actor model.ActorRequest) (int, error) {
	query := `
		INSERT INTO actors (name, birth_date)
		VALUES (?, ?)
	`

	result, err := r.db.Exec(
		query,
		actor.Name,
		actor.BirthDate,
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

// GetActorByID gets an existing actor by ID.
func (r *actorRepository) GetActorByID(id int) (model.Actor, error) {
	query := `
		SELECT id, name, birth_date
		FROM actors
		WHERE id = ?
	`

	var actor model.Actor

	err := r.db.QueryRow(query, id).Scan(
		&actor.ID,
		&actor.Name,
		&actor.BirthDate,
	)
	if err != nil {
		return model.Actor{}, err
	}

	return actor, nil
}

// GetAllActors gets all actors from the database.
func (r *actorRepository) GetAllActors() ([]model.Actor, error) {
	query := `
		SELECT id, name, birth_date
		FROM actors
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var actors []model.Actor

	for rows.Next() {
		var actor model.Actor

		err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		)
		if err != nil {
			return nil, err
		}

		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return actors, nil
}

func (r *actorRepository) UpdateActor(id int, actor model.ActorRequest) error {
	result, err := r.db.Exec(`
		UPDATE actors
		SET name = ?, birth_date = ?
		WHERE id = ?
	`,
		actor.Name,
		actor.BirthDate,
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
		return fmt.Errorf("actor Entity not found with %d id to delete", id)
	}

	return nil
}
func (r *actorRepository) DeleteActor(id int) error {
	result, err := r.db.Exec(`
		DELETE FROM actors
		WHERE id = ?
	`, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("actor Entity not found with %d id to delete", id)
	}

	return nil
}

// IsActorInUse is going to be called by service when a delete request come
func (r *actorRepository) IsActorInUse(id int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM movie_actors
			WHERE actor_id = ?
		)
	`

	var exists bool

	err := r.db.QueryRow(query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
