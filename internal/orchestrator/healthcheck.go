package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
)

const (
	healthCheckInterval = 10 * time.Second
	maxProbeAgents      = 3
)

// HealthChecker coordinates distributed health probes. For each container it
// selects a set of agent hosts (different from the container's own host) and
// asks them to run the probe. A container is considered healthy if at least one
// agent reports success.
type HealthChecker struct {
	store    store.Store
	eventBus events.Bus
	agentHub AgentHub
	logger   zerolog.Logger
}

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(
	store store.Store,
	eventBus events.Bus,
	agentHub AgentHub,
	logger zerolog.Logger,
) *HealthChecker {
	return &HealthChecker{
		store:    store,
		eventBus: eventBus,
		agentHub: agentHub,
		logger:   logger.With().Str("component", "healthchecker").Logger(),
	}
}

// Start launches a goroutine that periodically checks all services with a
// health_check configuration. Stops when the context is cancelled.
func (hc *HealthChecker) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(healthCheckInterval)
		defer ticker.Stop()

		hc.logger.Info().Msg("health checker started")

		for {
			select {
			case <-ctx.Done():
				hc.logger.Info().Msg("health checker stopped")
				return
			case <-ticker.C:
				hc.checkAll(ctx)
			}
		}
	}()
}

// checkAll iterates over all environments and services to run health probes.
func (hc *HealthChecker) checkAll(ctx context.Context) {
	envs, err := hc.store.ListEnvironments(ctx)
	if err != nil {
		hc.logger.Error().Err(err).Msg("failed to list environments for health check")
		return
	}

	for _, env := range envs {
		if env.State != models.EnvironmentActive {
			continue
		}

		services, err := hc.store.ListServicesInEnvironment(ctx, env.ID)
		if err != nil {
			hc.logger.Error().Err(err).Str("env_id", env.ID.String()).Msg("failed to list services for health check")
			continue
		}

		for _, svc := range services {
			if svc.HealthCheck == nil {
				continue
			}
			if svc.State == models.ServiceRemoved || svc.State == models.ServiceInactive {
				continue
			}
			hc.checkService(ctx, env.ID, svc)
		}
	}
}

// checkService runs health probes for every running container of the service.
// Each probe is sent to up to 3 agent hosts that are different from the
// container's own host, providing a distributed view of reachability.
func (hc *HealthChecker) checkService(ctx context.Context, envID uuid.UUID, svc *models.Service) {
	containers, err := hc.store.ListContainersByService(ctx, svc.ID)
	if err != nil {
		hc.logger.Error().Err(err).
			Str("service_id", svc.ID.String()).
			Msg("failed to list containers for health check")
		return
	}

	hosts, err := hc.store.ListActiveHosts(ctx, envID)
	if err != nil {
		hc.logger.Error().Err(err).
			Str("env_id", envID.String()).
			Msg("failed to list active hosts for health probes")
		return
	}

	for _, c := range containers {
		if c.State != models.ContainerRunning {
			continue
		}

		probeHosts := selectProbeHosts(hosts, c.HostID, maxProbeAgents)
		if len(probeHosts) == 0 {
			hc.logger.Warn().
				Str("container_id", c.ID.String()).
				Str("host_id", c.HostID.String()).
				Msg("no other hosts available for distributed health probe")
			continue
		}

		for _, ph := range probeHosts {
			if err := hc.sendProbe(ctx, ph.ID, c, svc.HealthCheck); err != nil {
				hc.logger.Error().Err(err).
					Str("container_id", c.ID.String()).
					Str("probe_host_id", ph.ID.String()).
					Msg("failed to send health probe")
			}
		}
	}
}

// sendProbe sends a healthcheck probe request to an agent on the given host.
func (hc *HealthChecker) sendProbe(
	ctx context.Context,
	probeHostID uuid.UUID,
	container *models.Container,
	check *models.HealthCheck,
) error {
	data, err := json.Marshal(map[string]interface{}{
		"container_id": container.ID.String(),
		"target_ip":    container.OverlayIP,
		"port":         check.Port,
		"protocol":     check.Protocol,
		"path":         check.Path,
		"timeout_ms":   check.TimeoutMS,
	})
	if err != nil {
		return fmt.Errorf("marshalling healthcheck probe data: %w", err)
	}

	msg := events.Message{
		Type:      events.HealthCheckProbe,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}

	return hc.agentHub.SendToHost(probeHostID, msg)
}

// ProcessHealthResult updates a container's health state and publishes an
// event if the state changed.
func (hc *HealthChecker) ProcessHealthResult(ctx context.Context, containerID uuid.UUID, healthy bool) error {
	container, err := hc.store.GetContainer(ctx, containerID)
	if err != nil {
		return fmt.Errorf("getting container %s: %w", containerID, err)
	}

	var newState models.HealthState
	if healthy {
		newState = models.HealthHealthy
	} else {
		newState = models.HealthUnhealthy
	}

	if container.HealthState == newState {
		return nil
	}

	if err := hc.store.UpdateContainerHealth(ctx, containerID, newState); err != nil {
		return fmt.Errorf("updating container %s health to %s: %w", containerID, newState, err)
	}

	hc.logger.Info().
		Str("container_id", containerID.String()).
		Str("service_id", container.ServiceID.String()).
		Str("old_state", string(container.HealthState)).
		Str("new_state", string(newState)).
		Msg("container health state changed")

	data, _ := json.Marshal(map[string]string{
		"container_id": containerID.String(),
		"service_id":   container.ServiceID.String(),
		"old_state":    string(container.HealthState),
		"new_state":    string(newState),
	})

	hc.eventBus.Publish(events.Message{
		Type:      events.HealthChanged,
		Data:      data,
		Timestamp: time.Now().UTC(),
	})

	return nil
}

// selectProbeHosts picks up to maxCount hosts that are different from the
// container's own host.
func selectProbeHosts(hosts []*models.Host, excludeHostID uuid.UUID, maxCount int) []*models.Host {
	var candidates []*models.Host
	for _, h := range hosts {
		if h.ID != excludeHostID {
			candidates = append(candidates, h)
		}
	}

	if len(candidates) <= maxCount {
		return candidates
	}

	return candidates[:maxCount]
}
