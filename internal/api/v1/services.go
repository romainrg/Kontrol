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

type ServiceHandler struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

func NewServiceHandler(s store.Store, eventBus events.Bus, logger zerolog.Logger) *ServiceHandler {
	return &ServiceHandler{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("handler", "services").Logger(),
	}
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svcs, err := h.store.ListServicesByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list services")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, svcs)
}

func (h *ServiceHandler) ListByStack(w http.ResponseWriter, r *http.Request) {
	stackID, err := parseUUID(r, "stackID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svcs, err := h.store.ListServicesByStack(r.Context(), stackID)
	if err != nil {
		h.logger.Error().Err(err).Str("stackID", stackID.String()).Msg("failed to list services by stack")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, svcs)
}

type createServiceRequest struct {
	StackID         uuid.UUID                 `json:"stack_id"`
	Name            string                    `json:"name"`
	Image           string                    `json:"image"`
	DesiredScale    int                       `json:"desired_scale"`
	Ports           []models.PortMapping      `json:"ports"`
	Expose          []string                  `json:"expose"`
	NetworkMode     string                    `json:"network_mode"`
	Volumes         []string                  `json:"volumes"`
	Environment     map[string]string         `json:"environment"`
	Labels          map[string]string         `json:"labels"`
	Links           []models.ServiceLink      `json:"links"`
	HealthCheck     *models.HealthCheck       `json:"health_check"`
	UpgradeStrategy models.UpgradeStrategy    `json:"upgrade_strategy"`
	SchedulingRules []models.SchedulingRule   `json:"scheduling_rules"`
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Image == "" {
		respondError(w, http.StatusBadRequest, "image is required")
		return
	}
	if req.StackID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "stack_id is required")
		return
	}

	if req.DesiredScale <= 0 {
		req.DesiredScale = 1
	}

	now := time.Now()
	svc := &models.Service{
		ID:              uuid.New(),
		StackID:         req.StackID,
		Name:            req.Name,
		State:           models.ServiceInactive,
		Image:           req.Image,
		DesiredScale:    req.DesiredScale,
		CurrentScale:    0,
		Ports:           req.Ports,
		Expose:          req.Expose,
		NetworkMode:     req.NetworkMode,
		Volumes:         req.Volumes,
		Environment:     req.Environment,
		Labels:          req.Labels,
		Links:           req.Links,
		HealthCheck:     req.HealthCheck,
		UpgradeStrategy: req.UpgradeStrategy,
		SchedulingRules: req.SchedulingRules,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := h.store.CreateService(r.Context(), svc); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "service already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", svc.ID.String()).Str("name", svc.Name).Msg("service created")
	respondJSON(w, http.StatusCreated, svc)
}

func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, svc)
}

type updateServiceRequest struct {
	Name            *string                   `json:"name,omitempty"`
	Image           *string                   `json:"image,omitempty"`
	DesiredScale    *int                      `json:"desired_scale,omitempty"`
	Ports           []models.PortMapping      `json:"ports,omitempty"`
	Environment     map[string]string         `json:"environment,omitempty"`
	Labels          map[string]string         `json:"labels,omitempty"`
	HealthCheck     *models.HealthCheck       `json:"health_check,omitempty"`
	UpgradeStrategy *models.UpgradeStrategy   `json:"upgrade_strategy,omitempty"`
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req updateServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name != nil {
		svc.Name = *req.Name
	}
	if req.Image != nil {
		svc.Image = *req.Image
	}
	if req.DesiredScale != nil {
		svc.DesiredScale = *req.DesiredScale
	}
	if req.Ports != nil {
		svc.Ports = req.Ports
	}
	if req.Environment != nil {
		svc.Environment = req.Environment
	}
	if req.Labels != nil {
		svc.Labels = req.Labels
	}
	if req.HealthCheck != nil {
		svc.HealthCheck = req.HealthCheck
	}
	if req.UpgradeStrategy != nil {
		svc.UpgradeStrategy = *req.UpgradeStrategy
	}
	svc.UpdatedAt = time.Now()

	if err := h.store.UpdateService(r.Context(), svc); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("service updated")
	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteService(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("service deleted")
	w.WriteHeader(http.StatusNoContent)
}

type scaleRequest struct {
	Scale int `json:"scale"`
}

func (h *ServiceHandler) Scale(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req scaleRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Scale < 0 {
		respondError(w, http.StatusBadRequest, "scale must be >= 0")
		return
	}

	if err := h.store.UpdateServiceScale(r.Context(), id, req.Scale); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Int("scale", req.Scale).Msg("failed to scale service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]interface{}{"service_id": id.String(), "scale": req.Scale})
	h.eventBus.Publish(events.Message{
		Type:      events.ServiceScale,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Int("scale", req.Scale).Msg("service scaled")
	respondJSON(w, http.StatusOK, map[string]interface{}{"id": id, "desired_scale": req.Scale})
}

func (h *ServiceHandler) Start(w http.ResponseWriter, r *http.Request) {
	h.setServiceState(w, r, models.ServiceActive, "started")
}

func (h *ServiceHandler) Stop(w http.ResponseWriter, r *http.Request) {
	h.setServiceState(w, r, models.ServiceInactive, "stopped")
}

func (h *ServiceHandler) Restart(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Publish stop then start
	data, _ := json.Marshal(map[string]string{"service_id": id.String()})
	h.eventBus.Publish(events.Message{
		Type:      events.ContainerStop,
		Data:      data,
		Timestamp: time.Now(),
	})
	h.eventBus.Publish(events.Message{
		Type:      events.ContainerStart,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Msg("service restarted")
	respondJSON(w, http.StatusOK, svc)
}

type upgradeRequest struct {
	Image string `json:"image"`
}

func (h *ServiceHandler) Upgrade(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if svc.State == models.ServiceUpgrading {
		respondError(w, http.StatusConflict, "service is already upgrading")
		return
	}

	var req upgradeRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Image == "" {
		respondError(w, http.StatusBadRequest, "image is required")
		return
	}

	svc.PreviousImage = svc.Image
	svc.Image = req.Image
	svc.State = models.ServiceUpgrading
	svc.UpgradeState = "upgrading"
	svc.UpdatedAt = time.Now()

	if err := h.store.UpdateService(r.Context(), svc); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to upgrade service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"service_id": id.String(), "image": req.Image})
	h.eventBus.Publish(events.Message{
		Type:      events.ServiceUpgrade,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Str("image", req.Image).Msg("service upgrade initiated")
	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) FinishUpgrade(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if svc.State != models.ServiceUpgraded && svc.State != models.ServiceUpgrading {
		respondError(w, http.StatusConflict, "service is not in upgradable state")
		return
	}

	svc.State = models.ServiceActive
	svc.UpgradeState = ""
	svc.PreviousImage = ""
	svc.UpdatedAt = time.Now()

	if err := h.store.UpdateService(r.Context(), svc); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to finish upgrade")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"service_id": id.String()})
	h.eventBus.Publish(events.Message{
		Type:      events.ServiceFinishUpgrade,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Msg("service upgrade finished")
	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) Rollback(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if svc.PreviousImage == "" {
		respondError(w, http.StatusConflict, "no previous image to rollback to")
		return
	}

	svc.Image = svc.PreviousImage
	svc.PreviousImage = ""
	svc.State = models.ServiceActive
	svc.UpgradeState = ""
	svc.UpdatedAt = time.Now()

	if err := h.store.UpdateService(r.Context(), svc); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to rollback service")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	data, _ := json.Marshal(map[string]string{"service_id": id.String()})
	h.eventBus.Publish(events.Message{
		Type:      events.ServiceRollback,
		Data:      data,
		Timestamp: time.Now(),
	})

	h.logger.Info().Str("id", id.String()).Msg("service rolled back")
	respondJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) setServiceState(w http.ResponseWriter, r *http.Request, state models.ServiceState, action string) {
	id, err := parseUUID(r, "serviceID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.UpdateServiceState(r.Context(), id, state); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "service not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update service state")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get service after state update")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Str("action", action).Msg("service state changed")
	respondJSON(w, http.StatusOK, svc)
}
