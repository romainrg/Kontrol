package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
)

// AgentHub sends commands to remote agents running on hosts.
type AgentHub interface {
	SendToHost(hostID uuid.UUID, msg events.Message) error
}

// Reconciler is the core reconciliation loop that drives the cluster toward
// desired state. Every tick it compares desired scale with current running
// containers and issues the necessary create / stop / remove commands.
type Reconciler struct {
	store     store.Store
	eventBus  events.Bus
	scheduler *Scheduler
	agentHub  AgentHub
	logger    zerolog.Logger

	// ipCounter is a simple monotonic counter used to allocate overlay IPs.
	ipCounter uint32
}

// NewReconciler creates a new Reconciler.
func NewReconciler(
	store store.Store,
	eventBus events.Bus,
	scheduler *Scheduler,
	agentHub AgentHub,
	logger zerolog.Logger,
) *Reconciler {
	return &Reconciler{
		store:     store,
		eventBus:  eventBus,
		scheduler: scheduler,
		agentHub:  agentHub,
		logger:    logger.With().Str("component", "reconciler").Logger(),
		ipCounter: 1,
	}
}

// Start launches the reconciliation loop in a background goroutine. The loop
// runs every 5 seconds and stops when the context is cancelled.
func (r *Reconciler) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		r.logger.Info().Msg("reconciler started")

		for {
			select {
			case <-ctx.Done():
				r.logger.Info().Msg("reconciler stopped")
				return
			case <-ticker.C:
				r.reconcileAll(ctx)
			}
		}
	}()
}

// reconcileAll lists every active environment and reconciles each one.
func (r *Reconciler) reconcileAll(ctx context.Context) {
	envs, err := r.store.ListEnvironments(ctx)
	if err != nil {
		r.logger.Error().Err(err).Msg("failed to list environments")
		return
	}

	for _, env := range envs {
		if env.State != models.EnvironmentActive {
			continue
		}
		if err := r.reconcileEnvironment(ctx, env.ID); err != nil {
			r.logger.Error().Err(err).Str("env_id", env.ID.String()).Msg("failed to reconcile environment")
		}
	}
}

// reconcileEnvironment reconciles every schedulable service in the given
// environment, adjusting container counts to match desired scale.
func (r *Reconciler) reconcileEnvironment(ctx context.Context, envID uuid.UUID) error {
	services, err := r.store.ListServicesInEnvironment(ctx, envID)
	if err != nil {
		return fmt.Errorf("listing services for env %s: %w", envID, err)
	}

	for _, svc := range services {
		if svc.IsLB || svc.IsExternal || svc.IsAlias {
			continue
		}
		if svc.State == models.ServiceRemoved || svc.State == models.ServiceInactive {
			continue
		}

		if err := r.reconcileService(ctx, envID, svc); err != nil {
			r.logger.Error().Err(err).
				Str("env_id", envID.String()).
				Str("service_id", svc.ID.String()).
				Msg("failed to reconcile service")
		}
	}

	return nil
}

// reconcileService compares running container count to desired scale and
// triggers scale up/down and unhealthy container handling.
func (r *Reconciler) reconcileService(ctx context.Context, envID uuid.UUID, svc *models.Service) error {
	containers, err := r.store.ListContainersByService(ctx, svc.ID)
	if err != nil {
		return fmt.Errorf("listing containers for service %s: %w", svc.ID, err)
	}

	running := 0
	for _, c := range containers {
		if c.State == models.ContainerRunning || c.State == models.ContainerStarting {
			running++
		}
	}

	desired := svc.DesiredScale

	switch {
	case running < desired:
		if err := r.scaleUp(ctx, envID, svc, desired-running); err != nil {
			return fmt.Errorf("scaling up service %s: %w", svc.ID, err)
		}
	case running > desired:
		if err := r.scaleDown(ctx, svc, containers, running-desired); err != nil {
			return fmt.Errorf("scaling down service %s: %w", svc.ID, err)
		}
	}

	if err := r.handleUnhealthyContainers(ctx, svc, containers); err != nil {
		return fmt.Errorf("handling unhealthy containers for service %s: %w", svc.ID, err)
	}

	// Update current_scale to reflect the actual running count after operations.
	newCount, err := r.store.CountContainersByService(ctx, svc.ID)
	if err != nil {
		return fmt.Errorf("counting containers for service %s: %w", svc.ID, err)
	}
	if newCount != svc.CurrentScale {
		svc.CurrentScale = newCount
		if err := r.store.UpdateService(ctx, svc); err != nil {
			return fmt.Errorf("updating current_scale for service %s: %w", svc.ID, err)
		}
	}

	return nil
}

// scaleUp creates the requested number of new containers for the service.
func (r *Reconciler) scaleUp(ctx context.Context, envID uuid.UUID, svc *models.Service, count int) error {
	r.logger.Info().
		Str("env_id", envID.String()).
		Str("service_id", svc.ID.String()).
		Int("count", count).
		Msg("scaling up service")

	for i := 0; i < count; i++ {
		host, err := r.scheduler.SelectHost(ctx, envID, svc.SchedulingRules, svc.SidekickOf)
		if err != nil {
			return fmt.Errorf("selecting host for container %d/%d: %w", i+1, count, err)
		}

		containerID := uuid.New()
		overlayIP := r.allocateOverlayIP()

		container := &models.Container{
			ID:          containerID,
			ServiceID:   svc.ID,
			HostID:      host.ID,
			Name:        fmt.Sprintf("%s-%s", svc.Name, containerID.String()[:8]),
			State:       models.ContainerStarting,
			HealthState: models.HealthInitializing,
			Image:       svc.Image,
			OverlayIP:   overlayIP,
			Ports:       svc.Ports,
			Env:         svc.Environment,
			Labels:      svc.Labels,
			CreatedAt:   time.Now().UTC(),
		}

		if err := r.store.CreateContainer(ctx, container); err != nil {
			return fmt.Errorf("creating container record: %w", err)
		}

		data, err := json.Marshal(map[string]interface{}{
			"container_id": containerID.String(),
			"image":        svc.Image,
			"name":         container.Name,
			"overlay_ip":   overlayIP,
			"ports":        svc.Ports,
			"env":          svc.Environment,
			"labels":       svc.Labels,
			"volumes":      svc.Volumes,
			"network_mode": svc.NetworkMode,
		})
		if err != nil {
			return fmt.Errorf("marshalling container.create data: %w", err)
		}

		msg := events.Message{
			Type:      events.ContainerCreate,
			Data:      data,
			Timestamp: time.Now().UTC(),
		}

		if err := r.agentHub.SendToHost(host.ID, msg); err != nil {
			r.logger.Error().Err(err).
				Str("host_id", host.ID.String()).
				Str("container_id", containerID.String()).
				Msg("failed to send container.create to agent")
		}
	}

	return nil
}

// scaleDown removes excess containers, preferring unhealthy ones first.
func (r *Reconciler) scaleDown(ctx context.Context, svc *models.Service, containers []*models.Container, count int) error {
	r.logger.Info().
		Str("service_id", svc.ID.String()).
		Int("count", count).
		Msg("scaling down service")

	// Sort candidates: unhealthy first, then by state.
	candidates := make([]*models.Container, 0, len(containers))
	var unhealthy, healthy []*models.Container
	for _, c := range containers {
		if c.State != models.ContainerRunning && c.State != models.ContainerStarting {
			continue
		}
		if c.HealthState == models.HealthUnhealthy {
			unhealthy = append(unhealthy, c)
		} else {
			healthy = append(healthy, c)
		}
	}
	candidates = append(candidates, unhealthy...)
	candidates = append(candidates, healthy...)

	removed := 0
	for _, c := range candidates {
		if removed >= count {
			break
		}
		if err := r.stopAndRemoveContainer(ctx, c); err != nil {
			r.logger.Error().Err(err).
				Str("container_id", c.ID.String()).
				Msg("failed to stop/remove container during scale down")
			continue
		}
		removed++
	}

	return nil
}

// handleUnhealthyContainers processes containers that have been marked unhealthy
// according to the service's healthcheck strategy.
func (r *Reconciler) handleUnhealthyContainers(ctx context.Context, svc *models.Service, containers []*models.Container) error {
	if svc.HealthCheck == nil {
		return nil
	}

	strategy := svc.HealthCheck.Strategy
	if strategy == "" || strategy == "none" {
		return nil
	}

	for _, c := range containers {
		if c.HealthState != models.HealthUnhealthy {
			continue
		}

		switch strategy {
		case "recreate":
			r.logger.Info().
				Str("service_id", svc.ID.String()).
				Str("container_id", c.ID.String()).
				Msg("recreating unhealthy container")

			if err := r.stopAndRemoveContainer(ctx, c); err != nil {
				r.logger.Error().Err(err).
					Str("container_id", c.ID.String()).
					Msg("failed to stop/remove unhealthy container for recreate")
			}
			// Next reconcile cycle will create a replacement.

		case "restart":
			r.logger.Info().
				Str("service_id", svc.ID.String()).
				Str("container_id", c.ID.String()).
				Msg("restarting unhealthy container")

			if err := r.restartContainer(ctx, c); err != nil {
				r.logger.Error().Err(err).
					Str("container_id", c.ID.String()).
					Msg("failed to restart unhealthy container")
			}
		}
	}

	return nil
}

// stopAndRemoveContainer sends stop + remove commands for a container.
func (r *Reconciler) stopAndRemoveContainer(ctx context.Context, c *models.Container) error {
	data, err := json.Marshal(map[string]string{
		"container_id": c.ID.String(),
		"docker_id":    c.DockerID,
	})
	if err != nil {
		return fmt.Errorf("marshalling stop data: %w", err)
	}

	stopMsg := events.Message{
		Type:      events.ContainerStop,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}
	if err := r.agentHub.SendToHost(c.HostID, stopMsg); err != nil {
		return fmt.Errorf("sending container.stop to host %s: %w", c.HostID, err)
	}

	removeMsg := events.Message{
		Type:      events.ContainerRemove,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}
	if err := r.agentHub.SendToHost(c.HostID, removeMsg); err != nil {
		return fmt.Errorf("sending container.remove to host %s: %w", c.HostID, err)
	}

	if err := r.store.UpdateContainerState(ctx, c.ID, models.ContainerStopping); err != nil {
		return fmt.Errorf("updating container state to stopping: %w", err)
	}

	return nil
}

// restartContainer sends a restart command for a container.
func (r *Reconciler) restartContainer(ctx context.Context, c *models.Container) error {
	data, err := json.Marshal(map[string]string{
		"container_id": c.ID.String(),
		"docker_id":    c.DockerID,
	})
	if err != nil {
		return fmt.Errorf("marshalling restart data: %w", err)
	}

	msg := events.Message{
		Type:      events.ContainerRestart,
		Data:      data,
		Timestamp: time.Now().UTC(),
	}
	if err := r.agentHub.SendToHost(c.HostID, msg); err != nil {
		return fmt.Errorf("sending container.restart to host %s: %w", c.HostID, err)
	}

	if err := r.store.UpdateContainerState(ctx, c.ID, models.ContainerRestarting); err != nil {
		return fmt.Errorf("updating container state to restarting: %w", err)
	}

	return nil
}

// allocateOverlayIP returns the next overlay IP using a simple incrementing
// counter. In production this would be replaced by proper IPAM.
func (r *Reconciler) allocateOverlayIP() string {
	n := atomic.AddUint32(&r.ipCounter, 1)
	// 10.42.x.y  — supports ~65k containers
	third := (n >> 8) & 0xFF
	fourth := n & 0xFF
	return fmt.Sprintf("10.42.%d.%d", third, fourth)
}
