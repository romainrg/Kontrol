package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/kontrol-sh/kontrol/internal/models"
)

func marshalContainerJSONB(ctr *models.Container) (portsJSON, envJSON, labelsJSON []byte, err error) {
	if portsJSON, err = json.Marshal(ctr.Ports); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal ports: %w", err)
	}
	if envJSON, err = json.Marshal(ctr.Env); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal env: %w", err)
	}
	if labelsJSON, err = json.Marshal(ctr.Labels); err != nil {
		return nil, nil, nil, fmt.Errorf("marshal labels: %w", err)
	}
	return
}

func scanContainerRow(row pgx.CollectableRow) (*models.Container, error) {
	var ctr models.Container
	var (
		portsRaw  json.RawMessage
		envRaw    json.RawMessage
		labelsRaw json.RawMessage
	)

	err := row.Scan(
		&ctr.ID, &ctr.ServiceID, &ctr.HostID, &ctr.DockerID,
		&ctr.Name, &ctr.State, &ctr.HealthState,
		&ctr.Image, &ctr.OverlayIP,
		&portsRaw, &envRaw, &labelsRaw,
		&ctr.RestartCount, &ctr.ExitCode,
		&ctr.StartedAt, &ctr.FinishedAt, &ctr.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(portsRaw, &ctr.Ports); err != nil {
		return nil, fmt.Errorf("unmarshal ports: %w", err)
	}
	if err := json.Unmarshal(envRaw, &ctr.Env); err != nil {
		return nil, fmt.Errorf("unmarshal env: %w", err)
	}
	if err := json.Unmarshal(labelsRaw, &ctr.Labels); err != nil {
		return nil, fmt.Errorf("unmarshal labels: %w", err)
	}

	return &ctr, nil
}

const containerColumns = `
	id, service_id, host_id, docker_id,
	name, state, health_state,
	image, overlay_ip,
	ports, env, labels,
	restart_count, exit_code,
	started_at, finished_at, created_at`

func (s *PgStore) CreateContainer(ctx context.Context, ctr *models.Container) error {
	if ctr.ID == uuid.Nil {
		ctr.ID = uuid.New()
	}
	ctr.CreatedAt = time.Now()

	portsJSON, envJSON, labelsJSON, err := marshalContainerJSONB(ctr)
	if err != nil {
		return fmt.Errorf("create container: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO containers (
			id, service_id, host_id, docker_id,
			name, state, health_state,
			image, overlay_ip,
			ports, env, labels,
			restart_count, exit_code,
			started_at, finished_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`,
		ctr.ID, ctr.ServiceID, ctr.HostID, ctr.DockerID,
		ctr.Name, ctr.State, ctr.HealthState,
		ctr.Image, ctr.OverlayIP,
		portsJSON, envJSON, labelsJSON,
		ctr.RestartCount, ctr.ExitCode,
		ctr.StartedAt, ctr.FinishedAt, ctr.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create container: %w", err)
	}
	return nil
}

func (s *PgStore) GetContainer(ctx context.Context, id uuid.UUID) (*models.Container, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+containerColumns+` FROM containers WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get container: %w", err)
	}
	defer rows.Close()

	ctr, err := pgx.CollectExactlyOneRow(rows, scanContainerRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get container: %w", err)
	}
	return ctr, nil
}

func (s *PgStore) ListContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+containerColumns+` FROM containers WHERE service_id = $1 ORDER BY created_at DESC`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list containers by service: %w", err)
	}
	defer rows.Close()

	ctrs, err := pgx.CollectRows(rows, scanContainerRow)
	if err != nil {
		return nil, fmt.Errorf("list containers by service: %w", err)
	}
	return ctrs, nil
}

func (s *PgStore) ListContainersByHost(ctx context.Context, hostID uuid.UUID) ([]*models.Container, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+containerColumns+` FROM containers WHERE host_id = $1 ORDER BY created_at DESC`, hostID)
	if err != nil {
		return nil, fmt.Errorf("list containers by host: %w", err)
	}
	defer rows.Close()

	ctrs, err := pgx.CollectRows(rows, scanContainerRow)
	if err != nil {
		return nil, fmt.Errorf("list containers by host: %w", err)
	}
	return ctrs, nil
}

func (s *PgStore) ListContainersByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Container, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+containerColumns+`
		FROM containers
		WHERE service_id IN (
			SELECT s.id FROM services s
			JOIN stacks st ON s.stack_id = st.id
			WHERE st.environment_id = $1
		)
		ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list containers by environment: %w", err)
	}
	defer rows.Close()

	ctrs, err := pgx.CollectRows(rows, scanContainerRow)
	if err != nil {
		return nil, fmt.Errorf("list containers by environment: %w", err)
	}
	return ctrs, nil
}

func (s *PgStore) ListHealthyContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+containerColumns+` FROM containers WHERE service_id = $1 AND health_state = 'healthy' ORDER BY created_at DESC`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list healthy containers by service: %w", err)
	}
	defer rows.Close()

	ctrs, err := pgx.CollectRows(rows, scanContainerRow)
	if err != nil {
		return nil, fmt.Errorf("list healthy containers by service: %w", err)
	}
	return ctrs, nil
}

func (s *PgStore) UpdateContainer(ctx context.Context, ctr *models.Container) error {
	portsJSON, envJSON, labelsJSON, err := marshalContainerJSONB(ctr)
	if err != nil {
		return fmt.Errorf("update container: %w", err)
	}

	tag, err := s.pool.Exec(ctx, `
		UPDATE containers SET
			service_id = $2, host_id = $3, docker_id = $4,
			name = $5, state = $6, health_state = $7,
			image = $8, overlay_ip = $9,
			ports = $10, env = $11, labels = $12,
			restart_count = $13, exit_code = $14,
			started_at = $15, finished_at = $16
		WHERE id = $1`,
		ctr.ID, ctr.ServiceID, ctr.HostID, ctr.DockerID,
		ctr.Name, ctr.State, ctr.HealthState,
		ctr.Image, ctr.OverlayIP,
		portsJSON, envJSON, labelsJSON,
		ctr.RestartCount, ctr.ExitCode,
		ctr.StartedAt, ctr.FinishedAt,
	)
	if err != nil {
		return fmt.Errorf("update container: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) UpdateContainerState(ctx context.Context, id uuid.UUID, state models.ContainerState) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE containers SET state = $2 WHERE id = $1`, id, state)
	if err != nil {
		return fmt.Errorf("update container state: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) UpdateContainerHealth(ctx context.Context, id uuid.UUID, health models.HealthState) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE containers SET health_state = $2 WHERE id = $1`, id, health)
	if err != nil {
		return fmt.Errorf("update container health: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteContainer(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM containers WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete container: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) CountContainersByService(ctx context.Context, serviceID uuid.UUID) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM containers WHERE service_id = $1`, serviceID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count containers by service: %w", err)
	}
	return count, nil
}

func (s *PgStore) CountRunningContainersByHost(ctx context.Context, hostID uuid.UUID) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM containers WHERE host_id = $1 AND state = 'running'`, hostID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count running containers by host: %w", err)
	}
	return count, nil
}
