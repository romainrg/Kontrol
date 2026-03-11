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

func (s *PgStore) CreateHost(ctx context.Context, host *models.Host) error {
	if host.ID == uuid.Nil {
		host.ID = uuid.New()
	}
	host.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO hosts (
			id, environment_id, name, ip, agent_state,
			cpu_total, mem_total_mb, disk_total_gb,
			cpu_used, mem_used_mb, disk_used_gb,
			labels, docker_version, os, kernel,
			registration_token, last_seen_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
		host.ID, host.EnvironmentID, host.Name, host.IP, host.AgentState,
		host.CPUTotal, host.MemTotalMB, host.DiskTotalGB,
		host.CPUUsed, host.MemUsedMB, host.DiskUsedGB,
		host.Labels, host.DockerVersion, host.OS, host.Kernel,
		host.RegistrationToken, host.LastSeenAt, host.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create host: %w", err)
	}
	return nil
}

func scanHost(row pgx.CollectableRow) (*models.Host, error) {
	var h models.Host
	err := row.Scan(
		&h.ID, &h.EnvironmentID, &h.Name, &h.IP, &h.AgentState,
		&h.CPUTotal, &h.MemTotalMB, &h.DiskTotalGB,
		&h.CPUUsed, &h.MemUsedMB, &h.DiskUsedGB,
		&h.Labels, &h.DockerVersion, &h.OS, &h.Kernel,
		&h.RegistrationToken, &h.LastSeenAt, &h.CreatedAt,
	)
	return &h, err
}

const hostColumns = `
	id, environment_id, name, ip, agent_state,
	cpu_total, mem_total_mb, disk_total_gb,
	cpu_used, mem_used_mb, disk_used_gb,
	labels, docker_version, os, kernel,
	registration_token, last_seen_at, created_at`

func (s *PgStore) GetHost(ctx context.Context, id uuid.UUID) (*models.Host, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+hostColumns+` FROM hosts WHERE id = $1`, id)

	var h models.Host
	err := row.Scan(
		&h.ID, &h.EnvironmentID, &h.Name, &h.IP, &h.AgentState,
		&h.CPUTotal, &h.MemTotalMB, &h.DiskTotalGB,
		&h.CPUUsed, &h.MemUsedMB, &h.DiskUsedGB,
		&h.Labels, &h.DockerVersion, &h.OS, &h.Kernel,
		&h.RegistrationToken, &h.LastSeenAt, &h.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get host: %w", err)
	}
	return &h, nil
}

func (s *PgStore) GetHostByToken(ctx context.Context, token string) (*models.Host, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+hostColumns+` FROM hosts WHERE registration_token = $1`, token)

	var h models.Host
	err := row.Scan(
		&h.ID, &h.EnvironmentID, &h.Name, &h.IP, &h.AgentState,
		&h.CPUTotal, &h.MemTotalMB, &h.DiskTotalGB,
		&h.CPUUsed, &h.MemUsedMB, &h.DiskUsedGB,
		&h.Labels, &h.DockerVersion, &h.OS, &h.Kernel,
		&h.RegistrationToken, &h.LastSeenAt, &h.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get host by token: %w", err)
	}
	return &h, nil
}

func (s *PgStore) ListHostsByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Host, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+hostColumns+` FROM hosts WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list hosts by environment: %w", err)
	}
	defer rows.Close()

	hosts, err := pgx.CollectRows(rows, scanHost)
	if err != nil {
		return nil, fmt.Errorf("list hosts by environment: %w", err)
	}
	return hosts, nil
}

func (s *PgStore) ListActiveHosts(ctx context.Context, envID uuid.UUID) ([]*models.Host, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+hostColumns+` FROM hosts WHERE environment_id = $1 AND agent_state = 'active' ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list active hosts: %w", err)
	}
	defer rows.Close()

	hosts, err := pgx.CollectRows(rows, scanHost)
	if err != nil {
		return nil, fmt.Errorf("list active hosts: %w", err)
	}
	return hosts, nil
}

func (s *PgStore) UpdateHost(ctx context.Context, host *models.Host) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE hosts SET
			name = $2, ip = $3, agent_state = $4,
			cpu_total = $5, mem_total_mb = $6, disk_total_gb = $7,
			cpu_used = $8, mem_used_mb = $9, disk_used_gb = $10,
			labels = $11, docker_version = $12, os = $13, kernel = $14,
			last_seen_at = $15
		WHERE id = $1`,
		host.ID, host.Name, host.IP, host.AgentState,
		host.CPUTotal, host.MemTotalMB, host.DiskTotalGB,
		host.CPUUsed, host.MemUsedMB, host.DiskUsedGB,
		host.Labels, host.DockerVersion, host.OS, host.Kernel,
		host.LastSeenAt,
	)
	if err != nil {
		return fmt.Errorf("update host: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) UpdateHostHeartbeat(ctx context.Context, id uuid.UUID, cpuUsed float64, memUsedMB, diskUsedGB int) error {
	now := time.Now()
	tag, err := s.pool.Exec(ctx, `
		UPDATE hosts SET cpu_used = $2, mem_used_mb = $3, disk_used_gb = $4, last_seen_at = $5
		WHERE id = $1`,
		id, cpuUsed, memUsedMB, diskUsedGB, now,
	)
	if err != nil {
		return fmt.Errorf("update host heartbeat: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteHost(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM hosts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete host: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
