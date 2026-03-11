package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type LoadBalancerHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewLoadBalancerHandler(s store.Store, logger zerolog.Logger) *LoadBalancerHandler {
	return &LoadBalancerHandler{
		store:  s,
		logger: logger.With().Str("handler", "loadbalancers").Logger(),
	}
}

func (h *LoadBalancerHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// LB services are regular services with IsLB=true
	svcs, err := h.store.ListServicesInEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list services")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	lbs := make([]*models.Service, 0)
	for _, svc := range svcs {
		if svc.IsLB {
			lbs = append(lbs, svc)
		}
	}

	respondJSON(w, http.StatusOK, lbs)
}

type createLBRequest struct {
	StackID        uuid.UUID        `json:"stack_id"`
	Name           string           `json:"name"`
	LBConfig       *models.LBConfig `json:"lb_config"`
	DesiredScale   int              `json:"desired_scale"`
}

func (h *LoadBalancerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createLBRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.StackID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "stack_id is required")
		return
	}
	if req.LBConfig == nil {
		respondError(w, http.StatusBadRequest, "lb_config is required")
		return
	}

	if req.DesiredScale <= 0 {
		req.DesiredScale = 1
	}

	now := time.Now()
	svc := &models.Service{
		ID:           uuid.New(),
		StackID:      req.StackID,
		Name:         req.Name,
		State:        models.ServiceInactive,
		Image:        "kontrol/lb:latest",
		DesiredScale: req.DesiredScale,
		IsLB:         true,
		LBConfig:     req.LBConfig,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := h.store.CreateService(r.Context(), svc); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "load balancer already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", svc.ID.String()).Str("name", svc.Name).Msg("load balancer created")
	respondJSON(w, http.StatusCreated, svc)
}

func (h *LoadBalancerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "lbID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "load balancer not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if !svc.IsLB {
		respondError(w, http.StatusNotFound, "load balancer not found")
		return
	}

	respondJSON(w, http.StatusOK, svc)
}

type updateLBRequest struct {
	LBConfig     *models.LBConfig `json:"lb_config,omitempty"`
	DesiredScale *int             `json:"desired_scale,omitempty"`
}

func (h *LoadBalancerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "lbID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "load balancer not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if !svc.IsLB {
		respondError(w, http.StatusNotFound, "load balancer not found")
		return
	}

	var req updateLBRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.LBConfig != nil {
		svc.LBConfig = req.LBConfig
	}
	if req.DesiredScale != nil {
		svc.DesiredScale = *req.DesiredScale
	}
	svc.UpdatedAt = time.Now()

	if err := h.store.UpdateService(r.Context(), svc); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("load balancer updated")
	respondJSON(w, http.StatusOK, svc)
}

func (h *LoadBalancerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "lbID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "load balancer not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if !svc.IsLB {
		respondError(w, http.StatusNotFound, "load balancer not found")
		return
	}

	if err := h.store.DeleteService(r.Context(), id); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("load balancer deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *LoadBalancerHandler) Stats(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "lbID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	svc, err := h.store.GetService(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "load balancer not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get load balancer")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if !svc.IsLB {
		respondError(w, http.StatusNotFound, "load balancer not found")
		return
	}

	// Stub: real stats would come from the LB agent
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"id":            svc.ID,
		"name":          svc.Name,
		"current_scale": svc.CurrentScale,
		"connections":   0,
		"requests_per_second": 0,
	})
}
