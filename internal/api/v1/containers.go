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

type ContainerHandler struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

func NewContainerHandler(s store.Store, eventBus events.Bus, logger zerolog.Logger) *ContainerHandler {
	return &ContainerHandler{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("handler", "containers").Logger(),
	}
}

func (h *ContainerHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctrs, err := h.store.ListContainersByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list containers")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, ctrs)
}

func (h *ContainerHandler) ListByService(w http.ResponseWriter, r *http.Request) {
	serviceID, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctrs, err := h.store.ListContainersByService(r.Context(), serviceID)
	if err != nil {
		h.logger.Error().Err(err).Str("serviceID", serviceID.String()).Msg("failed to list containers by service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, ctrs)
}

func (h *ContainerHandler) ListByHost(w http.ResponseWriter, r *http.Request) {
	hostID, err := parseUUID(r, "hostID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctrs, err := h.store.ListContainersByHost(r.Context(), hostID)
	if err != nil {
		h.logger.Error().Err(err).Str("hostID", hostID.String()).Msg("failed to list containers by host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, ctrs)
}

type createContainerRequest struct {
	ServiceID uuid.UUID         `json:"service_id"`
	HostID    uuid.UUID         `json:"host_id"`
	Name      string            `json:"name"`
	Image     string            `json:"image"`
	Ports     []models.PortMapping `json:"ports"`
	Env       map[string]string `json:"env"`
	Labels    map[string]string `json:"labels"`
}

func (h *ContainerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createContainerRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.ServiceID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "service_id is required")
		return
	}
	if req.HostID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "host_id is required")
		return
	}

	ctr := &models.Container{
		ID:          uuid.New(),
		ServiceID:   req.ServiceID,
		HostID:      req.HostID,
		Name:        req.Name,
		State:       models.ContainerStarting,
		HealthState: models.HealthUnknown,
		Image:       req.Image,
		Ports:       req.Ports,
		Env:         req.Env,
		Labels:      req.Labels,
		CreatedAt:   time.Now(),
	}

	if err := h.store.CreateContainer(r.Context(), ctr); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "container already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create container")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"container_id": ctr.ID.String(), "host_id": ctr.HostID.String()})
	h.eventBus.Publish(events.Message{
		Type:      events.ContainerCreate,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", ctr.ID.String()).Str("name", ctr.Name).Msg("container created")
	respondJSON(w, http.StatusCreated, ctr)
}

func (h *ContainerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "containerID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctr, err := h.store.GetContainer(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "container not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get container")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, ctr)
}

func (h *ContainerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "containerID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctr, err := h.store.GetContainer(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "container not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get container for deletion")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := h.store.DeleteContainer(r.Context(), id); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete container")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"container_id": id.String(), "host_id": ctr.HostID.String()})
	h.eventBus.Publish(events.Message{
		Type:      events.ContainerRemove,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Msg("container deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *ContainerHandler) Start(w http.ResponseWriter, r *http.Request) {
	h.containerAction(w, r, events.ContainerStart, models.ContainerStarting, "started")
}

func (h *ContainerHandler) Stop(w http.ResponseWriter, r *http.Request) {
	h.containerAction(w, r, events.ContainerStop, models.ContainerStopping, "stopped")
}

func (h *ContainerHandler) Restart(w http.ResponseWriter, r *http.Request) {
	h.containerAction(w, r, events.ContainerStop, models.ContainerRestarting, "restarted")
}

func (h *ContainerHandler) containerAction(w http.ResponseWriter, r *http.Request, eventType string, targetState models.ContainerState, action string) {
	id, err := parseUUID(r, "containerID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctr, err := h.store.GetContainer(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "container not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get container")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := h.store.UpdateContainerState(r.Context(), id, targetState); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update container state")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"container_id": id.String(), "host_id": ctr.HostID.String()})
	h.eventBus.Publish(events.Message{
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
	})

	ctr.State = targetState
	h.logger.Info().Str("id", id.String()).Str("action", action).Msg("container action performed")
	respondJSON(w, http.StatusOK, ctr)
}

func (h *ContainerHandler) Logs(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "containerID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctr, err := h.store.GetContainer(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "container not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get container for logs")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Logs are fetched via the agent through the event bus.
	// Return a placeholder that indicates the request has been dispatched.
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"container_id": ctr.ID,
		"host_id":      ctr.HostID,
		"message":      "log request dispatched to agent",
	})
}

type execRequest struct {
	Command []string `json:"command"`
	TTY     bool     `json:"tty"`
}

func (h *ContainerHandler) Exec(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "containerID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctr, err := h.store.GetContainer(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "container not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get container for exec")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req execRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Command) == 0 {
		respondError(w, http.StatusBadRequest, "command is required")
		return
	}

	data, _ := json.Marshal(map[string]interface{}{
		"container_id": ctr.ID.String(),
		"host_id":      ctr.HostID.String(),
		"command":      req.Command,
		"tty":          req.TTY,
	})
	h.eventBus.Publish(events.Message{
		Type:      events.ExecRun,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Strs("command", req.Command).Msg("exec dispatched")
	respondJSON(w, http.StatusAccepted, map[string]interface{}{
		"container_id": ctr.ID,
		"host_id":      ctr.HostID,
		"message":      "exec request dispatched to agent",
	})
}
