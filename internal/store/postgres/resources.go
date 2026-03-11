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

// ---------------------------------------------------------------------------
// Volumes
// ---------------------------------------------------------------------------

func scanVolume(row pgx.CollectableRow) (*models.Volume, error) {
	var v models.Volume
	var driverOptsRaw, labelsRaw json.RawMessage

	err := row.Scan(&v.ID, &v.EnvironmentID, &v.Name, &v.Driver, &driverOptsRaw, &labelsRaw, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(driverOptsRaw, &v.DriverOpts); err != nil {
		return nil, fmt.Errorf("unmarshal driver_opts: %w", err)
	}
	if err := json.Unmarshal(labelsRaw, &v.Labels); err != nil {
		return nil, fmt.Errorf("unmarshal labels: %w", err)
	}
	return &v, nil
}

const volumeColumns = `id, environment_id, name, driver, driver_opts, labels, created_at`

func (s *PgStore) CreateVolume(ctx context.Context, vol *models.Volume) error {
	if vol.ID == uuid.Nil {
		vol.ID = uuid.New()
	}
	vol.CreatedAt = time.Now()

	driverOptsJSON, err := json.Marshal(vol.DriverOpts)
	if err != nil {
		return fmt.Errorf("create volume: marshal driver_opts: %w", err)
	}
	labelsJSON, err := json.Marshal(vol.Labels)
	if err != nil {
		return fmt.Errorf("create volume: marshal labels: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO volumes (id, environment_id, name, driver, driver_opts, labels, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		vol.ID, vol.EnvironmentID, vol.Name, vol.Driver, driverOptsJSON, labelsJSON, vol.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create volume: %w", err)
	}
	return nil
}

func (s *PgStore) GetVolume(ctx context.Context, id uuid.UUID) (*models.Volume, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+volumeColumns+` FROM volumes WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get volume: %w", err)
	}
	defer rows.Close()

	vol, err := pgx.CollectExactlyOneRow(rows, scanVolume)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get volume: %w", err)
	}
	return vol, nil
}

func (s *PgStore) ListVolumesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Volume, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+volumeColumns+` FROM volumes WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list volumes by environment: %w", err)
	}
	defer rows.Close()

	vols, err := pgx.CollectRows(rows, scanVolume)
	if err != nil {
		return nil, fmt.Errorf("list volumes by environment: %w", err)
	}
	return vols, nil
}

func (s *PgStore) DeleteVolume(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM volumes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete volume: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Networks
// ---------------------------------------------------------------------------

func scanNetwork(row pgx.CollectableRow) (*models.Network, error) {
	var n models.Network
	var labelsRaw json.RawMessage

	err := row.Scan(
		&n.ID, &n.EnvironmentID, &n.Name, &n.Driver,
		&n.Subnet, &n.Gateway, &n.Internal, &labelsRaw, &n.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(labelsRaw, &n.Labels); err != nil {
		return nil, fmt.Errorf("unmarshal labels: %w", err)
	}
	return &n, nil
}

const networkColumns = `id, environment_id, name, driver, subnet, gateway, internal, labels, created_at`

func (s *PgStore) CreateNetwork(ctx context.Context, net *models.Network) error {
	if net.ID == uuid.Nil {
		net.ID = uuid.New()
	}
	net.CreatedAt = time.Now()

	labelsJSON, err := json.Marshal(net.Labels)
	if err != nil {
		return fmt.Errorf("create network: marshal labels: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO networks (id, environment_id, name, driver, subnet, gateway, internal, labels, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		net.ID, net.EnvironmentID, net.Name, net.Driver,
		net.Subnet, net.Gateway, net.Internal, labelsJSON, net.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create network: %w", err)
	}
	return nil
}

func (s *PgStore) GetNetwork(ctx context.Context, id uuid.UUID) (*models.Network, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+networkColumns+` FROM networks WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get network: %w", err)
	}
	defer rows.Close()

	net, err := pgx.CollectExactlyOneRow(rows, scanNetwork)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get network: %w", err)
	}
	return net, nil
}

func (s *PgStore) ListNetworksByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Network, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+networkColumns+` FROM networks WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list networks by environment: %w", err)
	}
	defer rows.Close()

	nets, err := pgx.CollectRows(rows, scanNetwork)
	if err != nil {
		return nil, fmt.Errorf("list networks by environment: %w", err)
	}
	return nets, nil
}

func (s *PgStore) DeleteNetwork(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM networks WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete network: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Secrets
// ---------------------------------------------------------------------------

func scanSecret(row pgx.CollectableRow) (*models.Secret, error) {
	var sec models.Secret
	err := row.Scan(
		&sec.ID, &sec.EnvironmentID, &sec.Name, &sec.ValueEncrypted,
		&sec.Type, &sec.CreatedAt, &sec.RotatedAt,
	)
	return &sec, err
}

const secretColumns = `id, environment_id, name, value_encrypted, type, created_at, rotated_at`

func (s *PgStore) CreateSecret(ctx context.Context, secret *models.Secret) error {
	if secret.ID == uuid.Nil {
		secret.ID = uuid.New()
	}
	secret.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO secrets (id, environment_id, name, value_encrypted, type, created_at, rotated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		secret.ID, secret.EnvironmentID, secret.Name, secret.ValueEncrypted,
		secret.Type, secret.CreatedAt, secret.RotatedAt,
	)
	if err != nil {
		return fmt.Errorf("create secret: %w", err)
	}
	return nil
}

func (s *PgStore) GetSecret(ctx context.Context, id uuid.UUID) (*models.Secret, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+secretColumns+` FROM secrets WHERE id = $1`, id)

	var sec models.Secret
	err := row.Scan(
		&sec.ID, &sec.EnvironmentID, &sec.Name, &sec.ValueEncrypted,
		&sec.Type, &sec.CreatedAt, &sec.RotatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get secret: %w", err)
	}
	return &sec, nil
}

func (s *PgStore) ListSecretsByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Secret, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+secretColumns+` FROM secrets WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list secrets by environment: %w", err)
	}
	defer rows.Close()

	secs, err := pgx.CollectRows(rows, scanSecret)
	if err != nil {
		return nil, fmt.Errorf("list secrets by environment: %w", err)
	}
	return secs, nil
}

func (s *PgStore) UpdateSecret(ctx context.Context, secret *models.Secret) error {
	now := time.Now()
	secret.RotatedAt = &now

	tag, err := s.pool.Exec(ctx, `
		UPDATE secrets SET
			name = $2, value_encrypted = $3, type = $4, rotated_at = $5
		WHERE id = $1`,
		secret.ID, secret.Name, secret.ValueEncrypted, secret.Type, secret.RotatedAt,
	)
	if err != nil {
		return fmt.Errorf("update secret: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteSecret(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM secrets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------------------
// Registries
// ---------------------------------------------------------------------------

func scanRegistry(row pgx.CollectableRow) (*models.Registry, error) {
	var r models.Registry
	err := row.Scan(
		&r.ID, &r.EnvironmentID, &r.Name, &r.ServerAddress,
		&r.Username, &r.PasswordEncrypted, &r.IsDefault, &r.CreatedAt,
	)
	return &r, err
}

const registryColumns = `id, environment_id, name, server_address, username, password_encrypted, is_default, created_at`

func (s *PgStore) CreateRegistry(ctx context.Context, reg *models.Registry) error {
	if reg.ID == uuid.Nil {
		reg.ID = uuid.New()
	}
	reg.CreatedAt = time.Now()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO registries (id, environment_id, name, server_address, username, password_encrypted, is_default, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		reg.ID, reg.EnvironmentID, reg.Name, reg.ServerAddress,
		reg.Username, reg.PasswordEncrypted, reg.IsDefault, reg.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create registry: %w", err)
	}
	return nil
}

func (s *PgStore) GetRegistry(ctx context.Context, id uuid.UUID) (*models.Registry, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+registryColumns+` FROM registries WHERE id = $1`, id)

	var r models.Registry
	err := row.Scan(
		&r.ID, &r.EnvironmentID, &r.Name, &r.ServerAddress,
		&r.Username, &r.PasswordEncrypted, &r.IsDefault, &r.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get registry: %w", err)
	}
	return &r, nil
}

func (s *PgStore) ListRegistriesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Registry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+registryColumns+` FROM registries WHERE environment_id = $1 ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list registries by environment: %w", err)
	}
	defer rows.Close()

	regs, err := pgx.CollectRows(rows, scanRegistry)
	if err != nil {
		return nil, fmt.Errorf("list registries by environment: %w", err)
	}
	return regs, nil
}

func (s *PgStore) DeleteRegistry(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM registries WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete registry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
