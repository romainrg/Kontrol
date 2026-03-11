package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type RegistrationHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewRegistrationHandler(s store.Store, logger zerolog.Logger) *RegistrationHandler {
	return &RegistrationHandler{
		store:  s,
		logger: logger.With().Str("handler", "registration").Logger(),
	}
}

type registerRequest struct {
	Name          string `json:"name"`
	IP            string `json:"ip"`
	CPUTotal      int    `json:"cpu_total"`
	MemTotalMB    int    `json:"mem_total_mb"`
	DiskTotalGB   int    `json:"disk_total_gb"`
	DockerVersion string `json:"docker_version"`
	OS            string `json:"os"`
	Kernel        string `json:"kernel"`
}

type registerResponse struct {
	HostID        string `json:"host_id"`
	EnvironmentID string `json:"environment_id"`
	Message       string `json:"message"`
}

func (h *RegistrationHandler) Register(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	if token == "" {
		respondError(w, http.StatusBadRequest, "missing registration token")
		return
	}

	host, err := h.store.GetHostByToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "invalid registration token")
			return
		}
		h.logger.Error().Err(err).Msg("failed to look up registration token")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	now := time.Now()
	if req.Name != "" {
		host.Name = req.Name
	}
	if req.IP != "" {
		host.IP = req.IP
	}
	host.CPUTotal = req.CPUTotal
	host.MemTotalMB = req.MemTotalMB
	host.DiskTotalGB = req.DiskTotalGB
	host.DockerVersion = req.DockerVersion
	host.OS = req.OS
	host.Kernel = req.Kernel
	host.AgentState = models.AgentActive
	host.LastSeenAt = &now

	if err := h.store.UpdateHost(r.Context(), host); err != nil {
		h.logger.Error().Err(err).Str("hostID", host.ID.String()).Msg("failed to update host during registration")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("hostID", host.ID.String()).Str("name", host.Name).Msg("host registered")
	respondJSON(w, http.StatusOK, registerResponse{
		HostID:        host.ID.String(),
		EnvironmentID: host.EnvironmentID.String(),
		Message:       "registered successfully",
	})
}
