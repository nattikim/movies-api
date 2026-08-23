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

func (h *ActorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateActor
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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
