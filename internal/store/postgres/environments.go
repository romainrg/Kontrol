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

func (s *PgStore) CreateEnvironment(ctx context.Context, env *models.Environment) error {
	if env.ID == uuid.Nil {
		env.ID = uuid.New()
	}
	now := time.Now()
	env.CreatedAt = now
	env.UpdatedAt = now

	_, err := s.pool.Exec(ctx, `
		INSERT INTO environments (id, name, description, state, orchestration, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		env.ID, env.Name, env.Description, env.State, env.Orchestration, env.CreatedAt, env.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create environment: %w", err)
	}
	return nil
}

func (s *PgStore) GetEnvironment(ctx context.Context, id uuid.UUID) (*models.Environment, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, name, description, state, orchestration, created_at, updated_at
		FROM environments WHERE id = $1`, id)

	var env models.Environment
	err := row.Scan(
		&env.ID, &env.Name, &env.Description, &env.State,
		&env.Orchestration, &env.CreatedAt, &env.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get environment: %w", err)
	}
	return &env, nil
}

func (s *PgStore) ListEnvironments(ctx context.Context) ([]*models.Environment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, description, state, orchestration, created_at, updated_at
		FROM environments ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list environments: %w", err)
	}
	defer rows.Close()

	envs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*models.Environment, error) {
		var env models.Environment
		err := row.Scan(
			&env.ID, &env.Name, &env.Description, &env.State,
			&env.Orchestration, &env.CreatedAt, &env.UpdatedAt,
		)
		return &env, err
	})
	if err != nil {
		return nil, fmt.Errorf("list environments: %w", err)
	}
	return envs, nil
}

func (s *PgStore) UpdateEnvironment(ctx context.Context, env *models.Environment) error {
	env.UpdatedAt = time.Now()

	tag, err := s.pool.Exec(ctx, `
		UPDATE environments
		SET name = $2, description = $3, state = $4, orchestration = $5, updated_at = $6
		WHERE id = $1`,
		env.ID, env.Name, env.Description, env.State, env.Orchestration, env.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update environment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteEnvironment(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM environments WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete environment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
