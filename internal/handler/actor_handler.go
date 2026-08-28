package handler

import (
	"encoding/json"
	"fmt"
	"movies-api/internal/model"
	"movies-api/internal/service"
	"net/http"
	"strconv"
	"strings"
)

type ActorHandler struct {
	actorService *service.ActorService
}

func NewActorHandler(actorService *service.ActorService) *ActorHandler {
	return &ActorHandler{actorService: actorService}
}

// Create creates a new actor.
// @Summary Create actor
// @Description Creates a new actor
// @Tags actors
// @Accept json
// @Produce json
// @Param actor body model.CreateActor true "Actor"
// @Success 201 {object} model.Actor
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/actors [post]
func (h *ActorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateActor
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	actor, err := h.actorService.Create(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, actor)
}

// GetByID returns an actor by ID.
//
// @Summary Get actor by ID
// @Description Returns the actor with the specified ID
// @Tags actors
// @Produce json
// @Param id path int true "Actor ID"
// @Success 200 {object} model.Actor
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/actors/{id} [get]
func (h *ActorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	actor, err := h.actorService.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, actor)
}

// GetAll returns all actors.
// @Summary Get all actors
// @Description Returns a list of all actors
// @Tags actors
// @Produce json
// @Success 200 {array} model.Actor
// @Failure 500 {object} model.ErrorResponse
// @Router /api/actors [get]
func (h *ActorHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	allowed := map[string]bool{
		"name": true,
	}
	for key := range query {
		if !allowed[key] {
			WriteError(w, fmt.Errorf("%w: unknown query parameter %q", model.ErrInvalidInput, key))
			return
		}
	}

	nameFilter := query.Get("name")
	actors, err := h.actorService.GetAll(r.Context(), nameFilter)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, actors)
}

// Update partially updates an actor.
// @Summary Update actor
// @Description Partially updates the actor with the specified ID
// @Tags actors
// @Accept json
// @Produce json
// @Param id path int true "Actor ID"
// @Param actor body model.UpdateActor true "Fields to update"
// @Success 200 {object} model.Actor
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/actors/{id} [patch]
func (h *ActorHandler) Update(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	var req model.UpdateActor
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		WriteError(w, fmt.Errorf("%w: request body: %w", model.ErrInvalidInput, err))
		return
	}

	actor, err := h.actorService.Update(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, actor)
}

// Delete deletes an actor.
// @Summary Delete actor
// @Description Deletes the actor with the specified ID. An actor that is currently related to a movie cannot be deleted.
// @Tags actors
// @Param id path int true "Actor ID"
// @Success 204 "No Content"
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/actors/{id} [delete]
func (h *ActorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimSpace(r.PathValue("id"))
	if value == "" {
		WriteError(w, fmt.Errorf("%w: actor id is required", model.ErrInvalidInput))
		return
	}

	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		WriteError(w, fmt.Errorf("%w '%s': actor id must be a positive integer", model.ErrInvalidInput, value))
		return
	}

	force := r.URL.Query().Get("force") == "true"

	if err := h.actorService.Delete(r.Context(), id, force); err != nil {
		WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
