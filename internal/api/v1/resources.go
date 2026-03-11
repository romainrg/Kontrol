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

// --- Volumes ---

type VolumeHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewVolumeHandler(s store.Store, logger zerolog.Logger) *VolumeHandler {
	return &VolumeHandler{
		store:  s,
		logger: logger.With().Str("handler", "volumes").Logger(),
	}
}

func (h *VolumeHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	vols, err := h.store.ListVolumesByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list volumes")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, vols)
}

type createVolumeRequest struct {
	EnvironmentID uuid.UUID         `json:"environment_id"`
	Name          string            `json:"name"`
	Driver        string            `json:"driver"`
	DriverOpts    map[string]string `json:"driver_opts"`
	Labels        map[string]string `json:"labels"`
}

func (h *VolumeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createVolumeRequest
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

	vol := &models.Volume{
		ID:            uuid.New(),
		EnvironmentID: req.EnvironmentID,
		Name:          req.Name,
		Driver:        req.Driver,
		DriverOpts:    req.DriverOpts,
		Labels:        req.Labels,
		CreatedAt:     time.Now(),
	}

	if err := h.store.CreateVolume(r.Context(), vol); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "volume already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create volume")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", vol.ID.String()).Str("name", vol.Name).Msg("volume created")
	respondJSON(w, http.StatusCreated, vol)
}

func (h *VolumeHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "volumeID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	vol, err := h.store.GetVolume(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "volume not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get volume")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, vol)
}

func (h *VolumeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "volumeID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteVolume(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "volume not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete volume")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("volume deleted")
	w.WriteHeader(http.StatusNoContent)
}

// --- Networks ---

type NetworkHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewNetworkHandler(s store.Store, logger zerolog.Logger) *NetworkHandler {
	return &NetworkHandler{
		store:  s,
		logger: logger.With().Str("handler", "networks").Logger(),
	}
}

func (h *NetworkHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	nets, err := h.store.ListNetworksByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list networks")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, nets)
}

type createNetworkRequest struct {
	EnvironmentID uuid.UUID         `json:"environment_id"`
	Name          string            `json:"name"`
	Driver        string            `json:"driver"`
	Subnet        string            `json:"subnet"`
	Gateway       string            `json:"gateway"`
	Internal      bool              `json:"internal"`
	Labels        map[string]string `json:"labels"`
}

func (h *NetworkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createNetworkRequest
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

	net := &models.Network{
		ID:            uuid.New(),
		EnvironmentID: req.EnvironmentID,
		Name:          req.Name,
		Driver:        req.Driver,
		Subnet:        req.Subnet,
		Gateway:       req.Gateway,
		Internal:      req.Internal,
		Labels:        req.Labels,
		CreatedAt:     time.Now(),
	}

	if err := h.store.CreateNetwork(r.Context(), net); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "network already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create network")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", net.ID.String()).Str("name", net.Name).Msg("network created")
	respondJSON(w, http.StatusCreated, net)
}

func (h *NetworkHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "networkID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	net, err := h.store.GetNetwork(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "network not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get network")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, net)
}

func (h *NetworkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "networkID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteNetwork(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "network not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete network")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("network deleted")
	w.WriteHeader(http.StatusNoContent)
}

// --- Secrets ---

type SecretHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewSecretHandler(s store.Store, logger zerolog.Logger) *SecretHandler {
	return &SecretHandler{
		store:  s,
		logger: logger.With().Str("handler", "secrets").Logger(),
	}
}

func (h *SecretHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	secrets, err := h.store.ListSecretsByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list secrets")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, secrets)
}

type createSecretRequest struct {
	EnvironmentID uuid.UUID `json:"environment_id"`
	Name          string    `json:"name"`
	Value         string    `json:"value"`
	Type          string    `json:"type"` // env, file
}

func (h *SecretHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createSecretRequest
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

	secret := &models.Secret{
		ID:             uuid.New(),
		EnvironmentID:  req.EnvironmentID,
		Name:           req.Name,
		ValueEncrypted: req.Value, // Encryption should be handled by the store layer
		Type:           req.Type,
		CreatedAt:      time.Now(),
	}

	if err := h.store.CreateSecret(r.Context(), secret); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "secret already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create secret")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", secret.ID.String()).Str("name", secret.Name).Msg("secret created")
	respondJSON(w, http.StatusCreated, secret)
}

func (h *SecretHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "secretID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	secret, err := h.store.GetSecret(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "secret not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get secret")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, secret)
}

type updateSecretRequest struct {
	Name  *string `json:"name,omitempty"`
	Value *string `json:"value,omitempty"`
	Type  *string `json:"type,omitempty"`
}

func (h *SecretHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "secretID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	secret, err := h.store.GetSecret(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "secret not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get secret")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req updateSecretRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name != nil {
		secret.Name = *req.Name
	}
	if req.Value != nil {
		secret.ValueEncrypted = *req.Value
		now := time.Now()
		secret.RotatedAt = &now
	}
	if req.Type != nil {
		secret.Type = *req.Type
	}

	if err := h.store.UpdateSecret(r.Context(), secret); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update secret")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("secret updated")
	respondJSON(w, http.StatusOK, secret)
}

func (h *SecretHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "secretID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteSecret(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "secret not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete secret")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("secret deleted")
	w.WriteHeader(http.StatusNoContent)
}

// --- Registries ---

type RegistryHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewRegistryHandler(s store.Store, logger zerolog.Logger) *RegistryHandler {
	return &RegistryHandler{
		store:  s,
		logger: logger.With().Str("handler", "registries").Logger(),
	}
}

func (h *RegistryHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	regs, err := h.store.ListRegistriesByEnvironment(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list registries")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, regs)
}

type createRegistryRequest struct {
	EnvironmentID uuid.UUID `json:"environment_id"`
	Name          string    `json:"name"`
	ServerAddress string    `json:"server_address"`
	Username      string    `json:"username"`
	Password      string    `json:"password"`
	IsDefault     bool      `json:"is_default"`
}

func (h *RegistryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRegistryRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.ServerAddress == "" {
		respondError(w, http.StatusBadRequest, "server_address is required")
		return
	}
	if req.EnvironmentID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "environment_id is required")
		return
	}

	reg := &models.Registry{
		ID:                uuid.New(),
		EnvironmentID:     req.EnvironmentID,
		Name:              req.Name,
		ServerAddress:     req.ServerAddress,
		Username:          req.Username,
		PasswordEncrypted: req.Password, // Encryption should be handled by the store layer
		IsDefault:         req.IsDefault,
		CreatedAt:         time.Now(),
	}

	if err := h.store.CreateRegistry(r.Context(), reg); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "registry already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create registry")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", reg.ID.String()).Str("name", reg.Name).Msg("registry created")
	respondJSON(w, http.StatusCreated, reg)
}

func (h *RegistryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "registryID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	reg, err := h.store.GetRegistry(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "registry not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get registry")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, reg)
}

func (h *RegistryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "registryID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteRegistry(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "registry not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete registry")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("registry deleted")
	w.WriteHeader(http.StatusNoContent)
}

// --- Events ---

type EventHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewEventHandler(s store.Store, logger zerolog.Logger) *EventHandler {
	return &EventHandler{
		store:  s,
		logger: logger.With().Str("handler", "events").Logger(),
	}
}

func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	page := 1
	limit := 50

	evts, err := h.store.ListEventsByEnvironment(r.Context(), envID, page, limit)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list events")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, evts)
}
