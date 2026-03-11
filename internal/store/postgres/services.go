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

func marshalServiceJSONB(svc *models.Service) (
	portsJSON, exposeJSON, volumesJSON, envJSON, labelsJSON,
	linksJSON, healthCheckJSON, upgradeStrategyJSON, schedulingRulesJSON,
	lbConfigJSON, externalIPsJSON []byte, err error,
) {
	if portsJSON, err = json.Marshal(svc.Ports); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal ports: %w", err)
	}
	if exposeJSON, err = json.Marshal(svc.Expose); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal expose: %w", err)
	}
	if volumesJSON, err = json.Marshal(svc.Volumes); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal volumes: %w", err)
	}
	if envJSON, err = json.Marshal(svc.Environment); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal environment: %w", err)
	}
	if labelsJSON, err = json.Marshal(svc.Labels); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal labels: %w", err)
	}
	if linksJSON, err = json.Marshal(svc.Links); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal links: %w", err)
	}
	if svc.HealthCheck != nil {
		if healthCheckJSON, err = json.Marshal(svc.HealthCheck); err != nil {
			return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal health_check: %w", err)
		}
	}
	if upgradeStrategyJSON, err = json.Marshal(svc.UpgradeStrategy); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal upgrade_strategy: %w", err)
	}
	if schedulingRulesJSON, err = json.Marshal(svc.SchedulingRules); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal scheduling_rules: %w", err)
	}
	if svc.LBConfig != nil {
		if lbConfigJSON, err = json.Marshal(svc.LBConfig); err != nil {
			return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal lb_config: %w", err)
		}
	}
	if externalIPsJSON, err = json.Marshal(svc.ExternalIPs); err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf("marshal external_ips: %w", err)
	}
	return
}

func scanServiceRow(row pgx.CollectableRow) (*models.Service, error) {
	var svc models.Service
	var (
		portsRaw            json.RawMessage
		exposeRaw           json.RawMessage
		volumesRaw          json.RawMessage
		envRaw              json.RawMessage
		labelsRaw           json.RawMessage
		linksRaw            json.RawMessage
		healthCheckRaw      *json.RawMessage
		upgradeStrategyRaw  json.RawMessage
		schedulingRulesRaw  json.RawMessage
		lbConfigRaw         *json.RawMessage
		externalIPsRaw      json.RawMessage
	)

	err := row.Scan(
		&svc.ID, &svc.StackID, &svc.Name, &svc.State,
		&svc.Image, &svc.DesiredScale, &svc.CurrentScale,
		&portsRaw, &exposeRaw, &svc.NetworkMode,
		&volumesRaw, &envRaw, &labelsRaw, &linksRaw,
		&healthCheckRaw, &upgradeStrategyRaw, &schedulingRulesRaw,
		&svc.SidekickOf, &svc.IsSidekick, &svc.IsLB, &lbConfigRaw,
		&svc.IsExternal, &externalIPsRaw, &svc.IsAlias,
		&svc.PreviousImage, &svc.UpgradeState,
		&svc.CreatedAt, &svc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(portsRaw, &svc.Ports); err != nil {
		return nil, fmt.Errorf("unmarshal ports: %w", err)
	}
	if err := json.Unmarshal(exposeRaw, &svc.Expose); err != nil {
		return nil, fmt.Errorf("unmarshal expose: %w", err)
	}
	if err := json.Unmarshal(volumesRaw, &svc.Volumes); err != nil {
		return nil, fmt.Errorf("unmarshal volumes: %w", err)
	}
	if err := json.Unmarshal(envRaw, &svc.Environment); err != nil {
		return nil, fmt.Errorf("unmarshal environment: %w", err)
	}
	if err := json.Unmarshal(labelsRaw, &svc.Labels); err != nil {
		return nil, fmt.Errorf("unmarshal labels: %w", err)
	}
	if err := json.Unmarshal(linksRaw, &svc.Links); err != nil {
		return nil, fmt.Errorf("unmarshal links: %w", err)
	}
	if healthCheckRaw != nil {
		svc.HealthCheck = &models.HealthCheck{}
		if err := json.Unmarshal(*healthCheckRaw, svc.HealthCheck); err != nil {
			return nil, fmt.Errorf("unmarshal health_check: %w", err)
		}
	}
	if err := json.Unmarshal(upgradeStrategyRaw, &svc.UpgradeStrategy); err != nil {
		return nil, fmt.Errorf("unmarshal upgrade_strategy: %w", err)
	}
	if err := json.Unmarshal(schedulingRulesRaw, &svc.SchedulingRules); err != nil {
		return nil, fmt.Errorf("unmarshal scheduling_rules: %w", err)
	}
	if lbConfigRaw != nil {
		svc.LBConfig = &models.LBConfig{}
		if err := json.Unmarshal(*lbConfigRaw, svc.LBConfig); err != nil {
			return nil, fmt.Errorf("unmarshal lb_config: %w", err)
		}
	}
	if err := json.Unmarshal(externalIPsRaw, &svc.ExternalIPs); err != nil {
		return nil, fmt.Errorf("unmarshal external_ips: %w", err)
	}

	return &svc, nil
}

const serviceColumns = `
	id, stack_id, name, state,
	image, desired_scale, current_scale,
	ports, expose, network_mode,
	volumes, environment, labels, links,
	health_check, upgrade_strategy, scheduling_rules,
	sidekick_of, is_sidekick, is_lb, lb_config,
	is_external, external_ips, is_alias,
	previous_image, upgrade_state,
	created_at, updated_at`

func (s *PgStore) CreateService(ctx context.Context, svc *models.Service) error {
	if svc.ID == uuid.Nil {
		svc.ID = uuid.New()
	}
	now := time.Now()
	svc.CreatedAt = now
	svc.UpdatedAt = now

	portsJSON, exposeJSON, volumesJSON, envJSON, labelsJSON,
		linksJSON, healthCheckJSON, upgradeStrategyJSON, schedulingRulesJSON,
		lbConfigJSON, externalIPsJSON, err := marshalServiceJSONB(svc)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO services (
			id, stack_id, name, state,
			image, desired_scale, current_scale,
			ports, expose, network_mode,
			volumes, environment, labels, links,
			health_check, upgrade_strategy, scheduling_rules,
			sidekick_of, is_sidekick, is_lb, lb_config,
			is_external, external_ips, is_alias,
			previous_image, upgrade_state,
			created_at, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28
		)`,
		svc.ID, svc.StackID, svc.Name, svc.State,
		svc.Image, svc.DesiredScale, svc.CurrentScale,
		portsJSON, exposeJSON, svc.NetworkMode,
		volumesJSON, envJSON, labelsJSON, linksJSON,
		healthCheckJSON, upgradeStrategyJSON, schedulingRulesJSON,
		svc.SidekickOf, svc.IsSidekick, svc.IsLB, lbConfigJSON,
		svc.IsExternal, externalIPsJSON, svc.IsAlias,
		svc.PreviousImage, svc.UpgradeState,
		svc.CreatedAt, svc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}
	return nil
}

func (s *PgStore) GetService(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+serviceColumns+` FROM services WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}
	defer rows.Close()

	svc, err := pgx.CollectExactlyOneRow(rows, scanServiceRow)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("get service: %w", err)
	}
	return svc, nil
}

func (s *PgStore) ListServicesByStack(ctx context.Context, stackID uuid.UUID) ([]*models.Service, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+serviceColumns+` FROM services WHERE stack_id = $1 ORDER BY created_at DESC`, stackID)
	if err != nil {
		return nil, fmt.Errorf("list services by stack: %w", err)
	}
	defer rows.Close()

	svcs, err := pgx.CollectRows(rows, scanServiceRow)
	if err != nil {
		return nil, fmt.Errorf("list services by stack: %w", err)
	}
	return svcs, nil
}

func (s *PgStore) ListServicesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Service, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+serviceColumns+`
		FROM services
		WHERE stack_id IN (SELECT id FROM stacks WHERE environment_id = $1)
		ORDER BY created_at DESC`, envID)
	if err != nil {
		return nil, fmt.Errorf("list services by environment: %w", err)
	}
	defer rows.Close()

	svcs, err := pgx.CollectRows(rows, scanServiceRow)
	if err != nil {
		return nil, fmt.Errorf("list services by environment: %w", err)
	}
	return svcs, nil
}

func (s *PgStore) ListServicesInEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Service, error) {
	return s.ListServicesByEnvironment(ctx, envID)
}

func (s *PgStore) UpdateService(ctx context.Context, svc *models.Service) error {
	svc.UpdatedAt = time.Now()

	portsJSON, exposeJSON, volumesJSON, envJSON, labelsJSON,
		linksJSON, healthCheckJSON, upgradeStrategyJSON, schedulingRulesJSON,
		lbConfigJSON, externalIPsJSON, err := marshalServiceJSONB(svc)
	if err != nil {
		return fmt.Errorf("update service: %w", err)
	}

	tag, err := s.pool.Exec(ctx, `
		UPDATE services SET
			stack_id = $2, name = $3, state = $4,
			image = $5, desired_scale = $6, current_scale = $7,
			ports = $8, expose = $9, network_mode = $10,
			volumes = $11, environment = $12, labels = $13, links = $14,
			health_check = $15, upgrade_strategy = $16, scheduling_rules = $17,
			sidekick_of = $18, is_sidekick = $19, is_lb = $20, lb_config = $21,
			is_external = $22, external_ips = $23, is_alias = $24,
			previous_image = $25, upgrade_state = $26,
			updated_at = $27
		WHERE id = $1`,
		svc.ID, svc.StackID, svc.Name, svc.State,
		svc.Image, svc.DesiredScale, svc.CurrentScale,
		portsJSON, exposeJSON, svc.NetworkMode,
		volumesJSON, envJSON, labelsJSON, linksJSON,
		healthCheckJSON, upgradeStrategyJSON, schedulingRulesJSON,
		svc.SidekickOf, svc.IsSidekick, svc.IsLB, lbConfigJSON,
		svc.IsExternal, externalIPsJSON, svc.IsAlias,
		svc.PreviousImage, svc.UpgradeState,
		svc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) UpdateServiceScale(ctx context.Context, id uuid.UUID, desiredScale int) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE services SET desired_scale = $2, updated_at = $3
		WHERE id = $1`,
		id, desiredScale, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update service scale: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) UpdateServiceState(ctx context.Context, id uuid.UUID, state models.ServiceState) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE services SET state = $2, updated_at = $3
		WHERE id = $1`,
		id, state, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update service state: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (s *PgStore) DeleteService(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM services WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
