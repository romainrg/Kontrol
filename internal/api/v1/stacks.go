package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type StackHandler struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

func NewStackHandler(s store.Store, eventBus events.Bus, logger zerolog.Logger) *StackHandler {
	return &StackHandler{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("handler", "stacks").Logger(),
	}
}

func (h *StackHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stacks, err := h.store.ListStacksByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list stacks")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, stacks)
}

type createStackRequest struct {
	EnvironmentID  uuid.UUID `json:"environment_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	DockerCompose  string    `json:"docker_compose"`
	KontrolCompose string    `json:"kontrol_compose"`
}

func (h *StackHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createStackRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.EnvironmentID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "environment_id is required")
		return
	}

	now := time.Now()
	stack := &models.Stack{
		ID:             uuid.New(),
		EnvironmentID:  req.EnvironmentID,
		Name:           req.Name,
		State:          models.StackInactive,
		Description:    req.Description,
		DockerCompose:  req.DockerCompose,
		KontrolCompose: req.KontrolCompose,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := h.store.CreateStack(r.Context(), stack); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "stack already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", stack.ID.String()).Str("name", stack.Name).Msg("stack created")
	respondJSON(w, http.StatusCreated, stack)
}

func (h *StackHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stack, err := h.store.GetStack(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, stack)
}

type updateStackRequest struct {
	Name           *string `json:"name,omitempty"`
	Description    *string `json:"description,omitempty"`
	DockerCompose  *string `json:"docker_compose,omitempty"`
	KontrolCompose *string `json:"kontrol_compose,omitempty"`
}

func (h *StackHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stack, err := h.store.GetStack(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req updateStackRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name != nil {
		stack.Name = *req.Name
	}
	if req.Description != nil {
		stack.Description = *req.Description
	}
	if req.DockerCompose != nil {
		stack.DockerCompose = *req.DockerCompose
	}
	if req.KontrolCompose != nil {
		stack.KontrolCompose = *req.KontrolCompose
	}
	stack.UpdatedAt = time.Now()

	if err := h.store.UpdateStack(r.Context(), stack); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("stack updated")
	respondJSON(w, http.StatusOK, stack)
}

func (h *StackHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteStack(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("stack deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *StackHandler) Start(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stack, err := h.store.GetStack(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	stack.State = models.StackActive
	stack.UpdatedAt = time.Now()

	if err := h.store.UpdateStack(r.Context(), stack); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to start stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	svcs, _ := h.store.ListServicesByStack(r.Context(), id)
	for _, svc := range svcs {
		data, _ := json.Marshal(map[string]string{"service_id": svc.ID.String()})
		h.eventBus.Publish(events.Message{
			Type:      events.ContainerStart,
			Data:      data,
			Timestamp: time.Now(),
		})
	}

	h.logger.Info().Str("id", id.String()).Msg("stack started")
	respondJSON(w, http.StatusOK, stack)
}

func (h *StackHandler) Stop(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stack, err := h.store.GetStack(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	stack.State = models.StackInactive
	stack.UpdatedAt = time.Now()

	if err := h.store.UpdateStack(r.Context(), stack); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to stop stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	svcs, _ := h.store.ListServicesByStack(r.Context(), id)
	for _, svc := range svcs {
		data, _ := json.Marshal(map[string]string{"service_id": svc.ID.String()})
		h.eventBus.Publish(events.Message{
			Type:      events.ContainerStop,
			Data:      data,
			Timestamp: time.Now(),
		})
	}

	h.logger.Info().Str("id", id.String()).Msg("stack stopped")
	respondJSON(w, http.StatusOK, stack)
}

type exportStackResponse struct {
	Stack    *models.Stack     `json:"stack"`
	Services []*models.Service `json:"services"`
}

func (h *StackHandler) Export(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	stack, err := h.store.GetStack(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "stack not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	svcs, err := h.store.ListServicesByStack(r.Context(), id)
	if err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to list services for export")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, exportStackResponse{
		Stack:    stack,
		Services: svcs,
	})
}
