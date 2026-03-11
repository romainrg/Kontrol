package v1

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/api/middleware"
	"github.com/kontrol-sh/kontrol/internal/auth"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

type AuthHandler struct {
	store      store.Store
	jwtService *auth.JWTService
	localAuth  *auth.LocalAuth
	logger     zerolog.Logger
}

func NewAuthHandler(s store.Store, jwtService *auth.JWTService, localAuth *auth.LocalAuth, logger zerolog.Logger) *AuthHandler {
	return &AuthHandler{
		store:      s,
		jwtService: jwtService,
		localAuth:  localAuth,
		logger:     logger.With().Str("handler", "auth").Logger(),
	}
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		h.logger.Warn().Err(err).Msg("invalid login request body")
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Login == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "login and password are required")
		return
	}

	user, err := h.localAuth.Authenticate(r.Context(), req.Login, req.Password)
	if err != nil {
		if errors.Is(err, models.ErrUnauthorized) || errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		h.logger.Error().Err(err).Str("login", req.Login).Msg("authentication failed")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	token, err := h.jwtService.GenerateToken(user)
	if err != nil {
		h.logger.Error().Err(err).Str("login", req.Login).Msg("token generation failed")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info().Str("login", req.Login).Msg("user logged in")
	respondJSON(w, http.StatusOK, loginResponse{Token: token, User: user})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Stateless JWT — logout is a no-op on the server side.
	// Clients should discard the token.
	respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "missing claims")
		return
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		h.logger.Error().Err(err).Msg("invalid user ID in token")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	user, err := h.store.GetUser(r.Context(), userID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			respondError(w, http.StatusNotFound, "user not found")
			return
		}
		h.logger.Error().Err(err).Msg("failed to fetch user")
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, user)
}
