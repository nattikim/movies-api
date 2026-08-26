package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"movies-api/internal/model"
)

// Concrete implementation
type ActorRepository struct {
	db *sql.DB
}

// NewActorRepository creates an ActorRepository and injects the database dependency.
func NewActorRepository(db *sql.DB) *ActorRepository {
	return &ActorRepository{
		db: db,
	}
}

// Create adds new actor to the database.
func (r *ActorRepository) Create(ctx context.Context, actor model.CreateActor) (int, error) {
	query := `
		INSERT INTO actors (name, birth_date)
		VALUES (?, ?)
	`

	result, err := r.db.ExecContext(ctx,
		query,
		actor.Name,
		actor.BirthDate,
	)
	if err != nil {
		return 0, fmt.Errorf("insert actor: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	return int(id), nil
}

// GetByID returns an existing actor by ID.
func (r *ActorRepository) GetByID(ctx context.Context, id int) (*model.Actor, error) {
	query := `
		SELECT id, name, birth_date
		FROM actors
		WHERE id = ?
	`
	var actor model.Actor

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&actor.ID,
		&actor.Name,
		&actor.BirthDate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("query actor: %w", err)
	}

	return &actor, nil
}

// GetAll returns all actors in ascending order by ID, optionally filtered by name (case-insensitive partial match).
func (r *ActorRepository) GetAll(ctx context.Context, nameFilter string) ([]model.Actor, error) {
	query := `
		SELECT id, name, birth_date
		FROM actors
	`
	var args []any
	nameFilter = strings.TrimSpace(nameFilter)
	if nameFilter != "" {
		query += " WHERE LOWER(name) LIKE '%' || LOWER(?) || '%'"
		args = append(args, nameFilter)
	}
	query += " ORDER BY id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query all actors: %w", err)
	}
	defer rows.Close()

	actors := make([]model.Actor, 0)

	for rows.Next() {
		var actor model.Actor

		err := rows.Scan(
			&actor.ID,
			&actor.Name,
			&actor.BirthDate,
		)
		if err != nil {
			return nil, fmt.Errorf("scan actor row: %w", err)
		}

		actors = append(actors, actor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return actors, nil
}

func (r *ActorRepository) Update(ctx context.Context, id int, actor model.CreateActor) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE actors
		SET name = ?, birth_date = ?
		WHERE id = ?
	`,
		actor.Name,
		actor.BirthDate,
		id,
	)
	if err != nil {
		return fmt.Errorf("update actor: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return nil
}

func (r *ActorRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM movie_actors
		WHERE actor_id = ?
	`, id); err != nil {
		return fmt.Errorf("delete actor relations: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		DELETE FROM actors
		WHERE id = ?
	`, id)
	if err != nil {
		return fmt.Errorf("delete actor: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return tx.Commit()
}

// IsActorInUse is going to be called by service when a delete request come
func (r *ActorRepository) IsInUse(ctx context.Context, id int) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM movie_actors
			WHERE actor_id = ?
		)
	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
