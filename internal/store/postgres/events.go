package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/kontrol-sh/kontrol/internal/models"
)

func scanEvent(row pgx.CollectableRow) (*models.Event, error) {
	var evt models.Event
	err := row.Scan(
		&evt.ID, &evt.EnvironmentID, &evt.ResourceType, &evt.ResourceID,
		&evt.Action, &evt.State, &evt.Message, &evt.Actor, &evt.CreatedAt,
	)
	return &evt, err
}

const eventColumns = `id, environment_id, resource_type, resource_id, action, state, message, actor, created_at`

func (s *PgStore) CreateEvent(ctx context.Context, evt *models.Event) error {
	if evt.ID == uuid.Nil {
		evt.ID = uuid.New()
	}
	evt.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO events (id, environment_id, resource_type, resource_id, action, state, message, actor, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		evt.ID, evt.EnvironmentID, evt.ResourceType, evt.ResourceID,
		evt.Action, evt.State, evt.Message, evt.Actor, evt.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create event: %w", err)
	}
	return nil
}

func (s *PgStore) ListEventsByEnvironment(ctx context.Context, envID uuid.UUID, page, limit int) ([]*models.Event, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	offset := (page - 1) * limit

	rows, err := s.pool.Query(ctx, `
		SELECT `+eventColumns+`
		FROM events
		WHERE environment_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`, envID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list events by environment: %w", err)
	}
	defer rows.Close()

	evts, err := pgx.CollectRows(rows, scanEvent)
	if err != nil {
		return nil, fmt.Errorf("list events by environment: %w", err)
	}
	return evts, nil
}
