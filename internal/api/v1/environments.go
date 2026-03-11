package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type EnvironmentHandler struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

func NewEnvironmentHandler(s store.Store, eventBus events.Bus, logger zerolog.Logger) *EnvironmentHandler {
	return &EnvironmentHandler{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("handler", "environments").Logger(),
	}
}

func (h *EnvironmentHandler) List(w http.ResponseWriter, r *http.Request) {
	envs, err := h.store.ListEnvironments(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("failed to list environments")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	respondJSON(w, http.StatusOK, envs)
}

type createEnvironmentRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	Orchestration string `json:"orchestration"`
}

func (h *EnvironmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createEnvironmentRequest
	if err := decodeJSON(r, &req); err != nil {
		h.logger.Warn().Err(err).Msg("invalid request body")
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	now := time.Now()
	env := &models.Environment{
		ID:            uuid.New(),
		Name:          req.Name,
		Description:   req.Description,
		State:         models.EnvironmentActive,
		Orchestration: req.Orchestration,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := h.store.CreateEnvironment(r.Context(), env); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "environment already exists")
			return
		}
		h.logger.Error().Err(err).Msg("failed to create environment")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", env.ID.String()).Str("name", env.Name).Msg("environment created")
	respondJSON(w, http.StatusCreated, env)
}

func (h *EnvironmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	env, err := h.store.GetEnvironment(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "environment not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get environment")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, env)
}

type updateEnvironmentRequest struct {
	Name          *string                  `json:"name,omitempty"`
	Description   *string                  `json:"description,omitempty"`
	State         *models.EnvironmentState `json:"state,omitempty"`
	Orchestration *string                  `json:"orchestration,omitempty"`
}

func (h *EnvironmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	env, err := h.store.GetEnvironment(r.Context(), id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "environment not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to get environment")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req updateEnvironmentRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name != nil {
		env.Name = *req.Name
	}
	if req.Description != nil {
		env.Description = *req.Description
	}
	if req.State != nil {
		env.State = *req.State
	}
	if req.Orchestration != nil {
		env.Orchestration = *req.Orchestration
	}
	env.UpdatedAt = time.Now()

	if err := h.store.UpdateEnvironment(r.Context(), env); err != nil {
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to update environment")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("environment updated")
	respondJSON(w, http.StatusOK, env)
}

func (h *EnvironmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.DeleteEnvironment(r.Context(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "environment not found")
			return
		}
		h.logger.Error().Err(err).Str("id", id.String()).Msg("failed to delete environment")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("id", id.String()).Msg("environment deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *EnvironmentHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	members, err := h.store.ListEnvironmentMembers(r.Context(), envID)
	if err != nil {
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to list members")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, members)
}

type addMemberRequest struct {
	UserID uuid.UUID        `json:"user_id"`
	Role   models.MemberRole `json:"role"`
}

func (h *EnvironmentHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req addMemberRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UserID == uuid.Nil {
		respondError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	member := &models.EnvironmentMember{
		EnvironmentID: envID,
		UserID:        req.UserID,
		Role:          req.Role,
	}

	if err := h.store.AddEnvironmentMember(r.Context(), member); err != nil {
		if errors.Is(err, models.ErrAlreadyExists) {
			respondError(w, http.StatusConflict, "member already exists")
			return
		}
		h.logger.Error().Err(err).Str("envID", envID.String()).Msg("failed to add member")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("envID", envID.String()).Str("userID", req.UserID.String()).Msg("member added")
	respondJSON(w, http.StatusCreated, member)
}

func (h *EnvironmentHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	envID, err := parseUUID(r, "envID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	userID, err := parseUUID(r, "userID")
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.store.RemoveEnvironmentMember(r.Context(), envID, userID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "member not found")
			return
		}
		h.logger.Error().Err(err).Str("envID", envID.String()).Str("userID", userID.String()).Msg("failed to remove member")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("envID", envID.String()).Str("userID", userID.String()).Msg("member removed")
	w.WriteHeader(http.StatusNoContent)
}
