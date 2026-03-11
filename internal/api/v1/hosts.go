package v1

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type HostHandler struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

func NewHostHandler(s store.Store, eventBus events.Bus, logger zerolog.Logger) *HostHandler {
	return &HostHandler{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("handler", "hosts").Logger(),
	}
}

func (h *HostHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	hosts, err := h.store.ListHostsByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list hosts")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, hosts)
}

type createHostRequest struct {
	EnvironmentID uuid.UUID `json:"environment_id"`
	Name          string    `json:"name"`
}

type createHostResponse struct {
	Host              *models.Host `json:"host"`
	RegistrationToken string       `json:"registration_token"`
	RegistrationURL   string       `json:"registration_url"`
	RegistrationCmd   string       `json:"registration_cmd"`
}

func (h *HostHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createHostRequest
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

	token, err := generateRegistrationToken()
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to generate registration token")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	host := &models.Host{
		ID:                uuid.New(),
		EnvironmentID:     req.EnvironmentID,
		Name:              req.Name,
		AgentState:        models.AgentInactive,
		Labels:            json.RawMessage(`{}`),
		RegistrationToken: token,
		CreatedAt:         time.Now(),
	}

	if err := h.store.CreateHost(r.Context(), host); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "host already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Build registration URL from the incoming request
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if fwd := r.Header.Get("X-Forwarded-Proto"); fwd != "" {
		scheme = fwd
	}
	serverAddr := r.Host
	if fwd := r.Header.Get("X-Forwarded-Host"); fwd != "" {
		serverAddr = fwd
	}
	regURL := fmt.Sprintf("%s://%s/v1/register/%s", scheme, serverAddr, token)
	regCmd := fmt.Sprintf("docker run -d --privileged \\\n  -v /var/run/docker.sock:/var/run/docker.sock \\\n  -v /var/lib/kontrol:/var/lib/kontrol \\\n  -e KONTROL_AGENT_IP=$(hostname -I | awk '{print $1}') \\\n  kontrol/agent:latest \\\n  %s", regURL)

	h.logger.Info().Str("id", host.ID.String()).Str("name", host.Name).Msg("host created")
	respondJSON(w, http.StatusCreated, createHostResponse{
		Host:              host,
		RegistrationToken: token,
		RegistrationURL:   regURL,
		RegistrationCmd:   regCmd,
	})
}

func (h *HostHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "hostID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	host, err := h.store.GetHost(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "host not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, host)
}

func (h *HostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "hostID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteHost(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "host not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("host deleted")
	w.WriteHeader(http.StatusNoContent)
}

type updateLabelsRequest struct {
	Labels map[string]string `json:"labels"`
}

func (h *HostHandler) UpdateLabels(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "hostID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req updateLabelsRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	host, err := h.store.GetHost(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "host not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	labelsJSON, err := json.Marshal(req.Labels)
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to marshal labels")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	host.Labels = labelsJSON

	if err := h.store.UpdateHost(r.Context(), host); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update host labels")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("host labels updated")
	respondJSON(w, http.StatusOK, host)
}

func (h *HostHandler) Activate(w http.ResponseWriter, r *http.Request) {
	h.setAgentState(w, r, models.AgentActive)
}

func (h *HostHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	h.setAgentState(w, r, models.AgentInactive)
}

func (h *HostHandler) setAgentState(w http.ResponseWriter, r *http.Request, state models.AgentState) {
	id, err := parseUUID(r, "hostID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	host, err := h.store.GetHost(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "host not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get host")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	host.AgentState = state
	if err := h.store.UpdateHost(r.Context(), host); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update host state")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Str("state", string(state)).Msg("host state changed")
	respondJSON(w, http.StatusOK, host)
}

func generateRegistrationToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
