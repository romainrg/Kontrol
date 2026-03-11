package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type CatalogHandler struct {
	store  store.Store
	logger zerolog.Logger
}

func NewCatalogHandler(s store.Store, logger zerolog.Logger) *CatalogHandler {
	return &CatalogHandler{
		store:  s,
		logger: logger.With().Str("handler", "catalog").Logger(),
	}
}

func (h *CatalogHandler) List(w http.ResponseWriter, r *http.Request) {
	// Stub: catalog listing will be backed by a catalog store in the future
	respondJSON(w, http.StatusOK, []interface{}{})
}

func (h *CatalogHandler) Get(w http.ResponseWriter, r *http.Request) {
	templateID := chi.URLParam(r, "templateID")
	if templateID == "" {
		respondError(w, http.StatusBadRequest, "missing template ID")
		return
	}

	// Stub: return not found until catalog store is implemented
	respondError(w, http.StatusNotFound, "template not found")
}

func (h *CatalogHandler) Sync(w http.ResponseWriter, r *http.Request) {
	// Stub: triggers a sync of the catalog from configured sources
	h.logger.Info().Msg("catalog sync requested")
	respondJSON(w, http.StatusAccepted, map[string]string{"message": "catalog sync initiated"})
}

type deployRequest struct {
	TemplateID    string            `json:"template_id"`
	EnvironmentID string            `json:"environment_id"`
	StackName     string            `json:"stack_name"`
	Answers       map[string]string `json:"answers"`
}

func (h *CatalogHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	var req deployRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.TemplateID == "" {
		respondError(w, http.StatusBadRequest, "template_id is required")
		return
	}
	if req.EnvironmentID == "" {
		respondError(w, http.StatusBadRequest, "environment_id is required")
		return
	}

	// Stub: deployment from catalog template
	h.logger.Info().Str("template", req.TemplateID).Str("env", req.EnvironmentID).Msg("catalog deploy requested")
	respondJSON(w, http.StatusAccepted, map[string]string{
		"message":     "deployment initiated",
		"template_id": req.TemplateID,
	})
}
