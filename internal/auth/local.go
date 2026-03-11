package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	GetUserByLogin(ctx context.Context, login string) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
}

type LocalAuth struct {
	store UserStore
}

func NewLocalAuth(store UserStore) *LocalAuth {
	return &LocalAuth{store: store}
}

func (a *LocalAuth) Authenticate(ctx context.Context, login, password string) (*models.User, error) {
	user, err := a.store.GetUserByLogin(ctx, login)
	if err != nil {
		return nil, fmt.Errorf("fetching user %q: %w", login, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		log.Warn().Str("login", login).Msg("invalid password attempt")
		return nil, models.ErrUnauthorized
	}

	return user, nil
}

func (a *LocalAuth) CreateUser(ctx context.Context, login, password, displayName, email string, isAdmin bool) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &models.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		Email:        email,
		IsAdmin:      isAdmin,
		AuthProvider: "local",
		CreatedAt:    time.Now(),
	}

	if err := a.store.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("creating user %q: %w", login, err)
	}

	log.Info().Str("login", login).Str("id", user.ID.String()).Msg("user created")
	return user, nil
}
