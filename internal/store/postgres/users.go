package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/kontrol-sh/kontrol/internal/models"
)

// ---------------------------------------------------------------------------
// Users
// ---------------------------------------------------------------------------

func scanUser(row pgx.CollectableRow) (*models.User, error) {
	var u models.User
	err := row.Scan(
		&u.ID, &u.Login, &u.PasswordHash, &u.DisplayName,
		&u.Email, &u.IsAdmin, &u.AuthProvider, &u.ExternalID, &u.CreatedAt,
	)
	return &u, err
}

const userColumns = `id, login, password_hash, display_name, email, is_admin, auth_provider, external_id, created_at`

func (s *PgStore) CreateUser(ctx context.Context, user *models.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	user.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (id, login, password_hash, display_name, email, is_admin, auth_provider, external_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		user.ID, user.Login, user.PasswordHash, user.DisplayName,
		user.Email, user.IsAdmin, user.AuthProvider, user.ExternalID, user.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (s *PgStore) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id)

	var u models.User
	err := row.Scan(
		&u.ID, &u.Login, &u.PasswordHash, &u.DisplayName,
		&u.Email, &u.IsAdmin, &u.AuthProvider, &u.ExternalID, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

func (s *PgStore) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE login = $1`, login)

	var u models.User
	err := row.Scan(
		&u.ID, &u.Login, &u.PasswordHash, &u.DisplayName,
		&u.Email, &u.IsAdmin, &u.AuthProvider, &u.ExternalID, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get user by login: %w", err)
	}
	return &u, nil
}

func (s *PgStore) ListUsers(ctx context.Context) ([]*models.User, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users, err := pgx.CollectRows(rows, scanUser)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

func (s *PgStore) UpdateUser(ctx context.Context, user *models.User) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET
			login = $2, password_hash = $3, display_name = $4,
			email = $5, is_admin = $6, auth_provider = $7, external_id = $8
		WHERE id = $1`,
		user.ID, user.Login, user.PasswordHash, user.DisplayName,
		user.Email, user.IsAdmin, user.AuthProvider, user.ExternalID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteUser(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Environment Members
// ---------------------------------------------------------------------------

func (s *PgStore) AddEnvironmentMember(ctx context.Context, member *models.EnvironmentMember) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO environment_members (environment_id, user_id, role)
		VALUES ($1, $2, $3)`,
		member.EnvironmentID, member.UserID, member.Role,
	)
	if err != nil {
		return fmt.Errorf("add environment member: %w", err)
	}
	return nil
}

func (s *PgStore) ListEnvironmentMembers(ctx context.Context, envID uuid.UUID) ([]*models.EnvironmentMember, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT environment_id, user_id, role
		FROM environment_members
		WHERE environment_id = $1`, envID)
	if err != nil {
		return nil, fmt.Errorf("list environment members: %w", err)
	}
	defer rows.Close()

	members, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*models.EnvironmentMember, error) {
		var m models.EnvironmentMember
		err := row.Scan(&m.EnvironmentID, &m.UserID, &m.Role)
		return &m, err
	})
	if err != nil {
		return nil, fmt.Errorf("list environment members: %w", err)
	}
	return members, nil
}

func (s *PgStore) GetEnvironmentMember(ctx context.Context, envID, userID uuid.UUID) (*models.EnvironmentMember, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT environment_id, user_id, role
		FROM environment_members
		WHERE environment_id = $1 AND user_id = $2`, envID, userID)

	var m models.EnvironmentMember
	err := row.Scan(&m.EnvironmentID, &m.UserID, &m.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get environment member: %w", err)
	}
	return &m, nil
}

func (s *PgStore) RemoveEnvironmentMember(ctx context.Context, envID, userID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM environment_members WHERE environment_id = $1 AND user_id = $2`,
		envID, userID,
	)
	if err != nil {
		return fmt.Errorf("remove environment member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// API Keys
// ---------------------------------------------------------------------------

func scanAPIKey(row pgx.CollectableRow) (*models.APIKey, error) {
	var k models.APIKey
	err := row.Scan(
		&k.ID, &k.EnvironmentID, &k.Name, &k.AccessKey,
		&k.SecretKeyHash, &k.CreatedAt, &k.LastUsedAt,
	)
	return &k, err
}

const apiKeyColumns = `id, environment_id, name, access_key, secret_key_hash, created_at, last_used_at`

func (s *PgStore) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
	if key.ID == uuid.Nil {
		key.ID = uuid.New()
	}
	key.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO api_keys (id, environment_id, name, access_key, secret_key_hash, created_at, last_used_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		key.ID, key.EnvironmentID, key.Name, key.AccessKey,
		key.SecretKeyHash, key.CreatedAt, key.LastUsedAt,
	)
	if err != nil {
		return fmt.Errorf("create api key: %w", err)
	}
	return nil
}

func (s *PgStore) GetAPIKeyByAccessKey(ctx context.Context, accessKey string) (*models.APIKey, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE access_key = $1`, accessKey)

	var k models.APIKey
	err := row.Scan(
		&k.ID, &k.EnvironmentID, &k.Name, &k.AccessKey,
		&k.SecretKeyHash, &k.CreatedAt, &k.LastUsedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get api key by access key: %w", err)
	}
	return &k, nil
}

func (s *PgStore) ListAPIKeysByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.APIKey, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list api keys by environment: %w", err)
	}
	defer rows.Close()

	keys, err := pgx.CollectRows(rows, scanAPIKey)
	if err != nil {
		return nil, fmt.Errorf("list api keys by environment: %w", err)
	}
	return keys, nil
}

func (s *PgStore) DeleteAPIKey(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM api_keys WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) TouchAPIKey(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	tag, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET last_used_at = $2 WHERE id = $1`, id, now)
	if err != nil {
		return fmt.Errorf("touch api key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
