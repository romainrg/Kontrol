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

func scanStack(row pgx.CollectableRow) (*models.Stack, error) {
	var st models.Stack
	err := row.Scan(
		&st.ID, &st.EnvironmentID, &st.Name, &st.State,
		&st.Description, &st.DockerCompose, &st.KontrolCompose,
		&st.CreatedAt, &st.UpdatedAt,
	)
	return &st, err
}

const stackColumns = `id, environment_id, name, state, description, docker_compose, kontrol_compose, created_at, updated_at`

func (s *PgStore) CreateStack(ctx context.Context, stack *models.Stack) error {
	if stack.ID == uuid.Nil {
		stack.ID = uuid.New()
	}
	now := time.Now()
	stack.CreatedAt = now
	stack.UpdatedAt = now

	_, err := s.pool.Exec(ctx, `
		INSERT INTO stacks (id, environment_id, name, state, description, docker_compose, kontrol_compose, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		stack.ID, stack.EnvironmentID, stack.Name, stack.State,
		stack.Description, stack.DockerCompose, stack.KontrolCompose,
		stack.CreatedAt, stack.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create stack: %w", err)
	}
	return nil
}

func (s *PgStore) GetStack(ctx context.Context, id uuid.UUID) (*models.Stack, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+stackColumns+` FROM stacks WHERE id = $1`, id)

	var st models.Stack
	err := row.Scan(
		&st.ID, &st.EnvironmentID, &st.Name, &st.State,
		&st.Description, &st.DockerCompose, &st.KontrolCompose,
		&st.CreatedAt, &st.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get stack: %w", err)
	}
	return &st, nil
}

func (s *PgStore) ListStacksByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Stack, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+stackColumns+` FROM stacks WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list stacks by environment: %w", err)
	}
	defer rows.Close()

	stacks, err := pgx.CollectRows(rows, scanStack)
	if err != nil {
		return nil, fmt.Errorf("list stacks by environment: %w", err)
	}
	return stacks, nil
}

func (s *PgStore) UpdateStack(ctx context.Context, stack *models.Stack) error {
	stack.UpdatedAt = time.Now()

	tag, err := s.pool.Exec(ctx, `
		UPDATE stacks SET
			name = $2, state = $3, description = $4,
			docker_compose = $5, kontrol_compose = $6, updated_at = $7
		WHERE id = $1`,
		stack.ID, stack.Name, stack.State, stack.Description,
		stack.DockerCompose, stack.KontrolCompose, stack.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update stack: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteStack(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM stacks WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete stack: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
