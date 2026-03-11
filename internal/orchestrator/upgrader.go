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

// Upgrader performs rolling upgrades and rollbacks for services. It replaces
// containers in batches according to the configured UpgradeStrategy.
type Upgrader struct {
	store     store.Store
	eventBus  events.Bus
	agentHub  AgentHub
	scheduler *Scheduler
	logger    zerolog.Logger
}

// NewUpgrader creates a new Upgrader.
func NewUpgrader(
	store store.Store,
	eventBus events.Bus,
	agentHub AgentHub,
	scheduler *Scheduler,
	logger zerolog.Logger,
) *Upgrader {
	return &Upgrader{
		store:     store,
		eventBus:  eventBus,
		agentHub:  agentHub,
		scheduler: scheduler,
		logger:    logger.With().Str("component", "upgrader").Logger(),
	}
}

// StartUpgrade initiates a rolling upgrade for the given service, replacing
// the image and cycling containers according to the upgrade strategy.
func (u *Upgrader) StartUpgrade(
	ctx context.Context,
	serviceID uuid.UUID,
	newImage string,
	strategy models.UpgradeStrategy,
) error {
	svc, err := u.store.GetService(ctx, serviceID)
	if err != nil {
		return fmt.Errorf("getting service %s: %w", serviceID, err)
	}

	u.logger.Info().
		Str("service_id", serviceID.String()).
		Str("old_image", svc.Image).
		Str("new_image", newImage).
		Int("batch_size", strategy.BatchSize).
		Bool("start_first", strategy.StartFirst).
		Msg("starting upgrade")

	// Save previous image for rollback.
	svc.PreviousImage = svc.Image
	svc.Image = newImage
	svc.UpgradeStrategy = strategy
	svc.State = models.ServiceUpgrading
	svc.UpgradeState = "upgrading"
	svc.UpdatedAt = time.Now().UTC()

	if err := u.store.UpdateService(ctx, svc); err != nil {
		return fmt.Errorf("updating service state to upgrading: %w", err)
	}

	containers, err := u.store.ListContainersByService(ctx, serviceID)
	if err != nil {
		return fmt.Errorf("listing containers for upgrade: %w", err)
	}

	// Filter to running containers that need upgrading (still on old image).
	var toUpgrade []*models.Container
	for _, c := range containers {
		if c.Image != newImage && (c.State == models.ContainerRunning || c.State == models.ContainerStarting) {
			toUpgrade = append(toUpgrade, c)
		}
	}

	batchSize := strategy.BatchSize
	if batchSize <= 0 {
		batchSize = 1
	}

	// Process in batches.
	for i := 0; i < len(toUpgrade); i += batchSize {
		end := i + batchSize
		if end > len(toUpgrade) {
			end = len(toUpgrade)
		}
		batch := toUpgrade[i:end]

		if strategy.StartFirst {
			// Create new containers first, then remove old ones.
			if err := u.createReplacements(ctx, svc, batch); err != nil {
				return fmt.Errorf("creating replacement containers (batch %d): %w", i/batchSize, err)
			}
			if err := u.removeOldContainers(ctx, batch); err != nil {
				return fmt.Errorf("removing old containers (batch %d): %w", i/batchSize, err)
			}
		} else {
			// Remove old containers first, then create new ones.
			if err := u.removeOldContainers(ctx, batch); err != nil {
				return fmt.Errorf("removing old containers (batch %d): %w", i/batchSize, err)
			}
			if err := u.createReplacements(ctx, svc, batch); err != nil {
				return fmt.Errorf("creating replacement containers (batch %d): %w", i/batchSize, err)
			}
		}

		// Wait between batches if there are more to process.
		if end < len(toUpgrade) && strategy.IntervalMS > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(strategy.IntervalMS) * time.Millisecond):
			}
		}
	}

	// Mark upgrade as completed, waiting for FinishUpgrade confirmation.
	svc.State = models.ServiceUpgraded
	svc.UpgradeState = "upgraded"
	svc.UpdatedAt = time.Now().UTC()
	if err := u.store.UpdateService(ctx, svc); err != nil {
		return fmt.Errorf("updating service state to upgraded: %w", err)
	}

	u.logger.Info().
		Str("service_id", serviceID.String()).
		Msg("upgrade completed, awaiting finish confirmation")

	return nil
}

// FinishUpgrade confirms a completed upgrade, setting the service back to
// active and clearing the rollback image.
func (u *Upgrader) FinishUpgrade(ctx context.Context, serviceID uuid.UUID) error {
	svc, err := u.store.GetService(ctx, serviceID)
	if err != nil {
		return fmt.Errorf("getting service %s: %w", serviceID, err)
	}

	if svc.UpgradeState != "upgraded" {
		return fmt.Errorf("service %s is not in upgraded state (current: %s)", serviceID, svc.UpgradeState)
	}

	u.logger.Info().
		Str("service_id", serviceID.String()).
		Msg("finishing upgrade")

	svc.State = models.ServiceActive
	svc.UpgradeState = ""
	svc.PreviousImage = ""
	svc.UpdatedAt = time.Now().UTC()

	if err := u.store.UpdateService(ctx, svc); err != nil {
		return fmt.Errorf("updating service state to active: %w", err)
	}

	return nil
}

// Rollback restores the previous image and triggers a new upgrade cycle to
// revert all containers.
func (u *Upgrader) Rollback(ctx context.Context, serviceID uuid.UUID) error {
	svc, err := u.store.GetService(ctx, serviceID)
	if err != nil {
		return fmt.Errorf("getting service %s: %w", serviceID, err)
	}

	if svc.PreviousImage == "" {
		return fmt.Errorf("service %s has no previous image to rollback to", serviceID)
	}

	u.logger.Info().
		Str("service_id", serviceID.String()).
		Str("current_image", svc.Image).
		Str("rollback_image", svc.PreviousImage).
		Msg("rolling back service")

	rollbackImage := svc.PreviousImage

	return u.StartUpgrade(ctx, serviceID, rollbackImage, svc.UpgradeStrategy)
}

// createReplacements creates new containers on suitable hosts to replace the
// old ones being upgraded.
func (u *Upgrader) createReplacements(ctx context.Context, svc *models.Service, oldContainers []*models.Container) error {
	for _, old := range oldContainers {
		// Determine the environment ID from the host.
		host, err := u.store.GetHost(ctx, old.HostID)
		if err != nil {
			return fmt.Errorf("getting host %s for container %s: %w", old.HostID, old.ID, err)
		}

		newHost, err := u.scheduler.SelectHost(ctx, host.EnvironmentID, svc.SchedulingRules, svc.SidekickOf)
		if err != nil {
			return fmt.Errorf("selecting host for replacement container: %w", err)
		}

		containerID := uuid.New()
		container := &models.Container{
			ID:          containerID,
			ServiceID:   svc.ID,
			HostID:      newHost.ID,
			Name:        fmt.Sprintf("%s-%s", svc.Name, containerID.String()[:8]),
			State:       models.ContainerStarting,
			HealthState: models.HealthInitializing,
			Image:       svc.Image,
			OverlayIP:   old.OverlayIP, // Reuse the overlay IP from the old container.
			Ports:       svc.Ports,
			Env:         svc.Environment,
			Labels:      svc.Labels,
			CreatedAt:   time.Now().UTC(),
		}

		if err := u.store.CreateContainer(ctx, container); err != nil {
			return fmt.Errorf("creating replacement container record: %w", err)
		}

		data, err := json.Marshal(map[string]interface{}{
			"container_id": containerID.String(),
			"image":        svc.Image,
			"name":         container.Name,
			"overlay_ip":   container.OverlayIP,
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

		if err := u.agentHub.SendToHost(newHost.ID, msg); err != nil {
			u.logger.Error().Err(err).
				Str("host_id", newHost.ID.String()).
				Str("container_id", containerID.String()).
				Msg("failed to send container.create for upgrade replacement")
		}
	}

	return nil
}

// removeOldContainers sends stop + remove commands for the given containers.
func (u *Upgrader) removeOldContainers(ctx context.Context, containers []*models.Container) error {
	for _, c := range containers {
		data, err := json.Marshal(map[string]string{
			"container_id": c.ID.String(),
			"docker_id":    c.DockerID,
		})
		if err != nil {
			return fmt.Errorf("marshalling stop data for container %s: %w", c.ID, err)
		}

		stopMsg := events.Message{
			Type:      events.ContainerStop,
			Data:      data,
			Timestamp: time.Now().UTC(),
		}
		if err := u.agentHub.SendToHost(c.HostID, stopMsg); err != nil {
			u.logger.Error().Err(err).
				Str("container_id", c.ID.String()).
				Str("host_id", c.HostID.String()).
				Msg("failed to send container.stop during upgrade")
		}

		removeMsg := events.Message{
			Type:      events.ContainerRemove,
			Data:      data,
			Timestamp: time.Now().UTC(),
		}
		if err := u.agentHub.SendToHost(c.HostID, removeMsg); err != nil {
			u.logger.Error().Err(err).
				Str("container_id", c.ID.String()).
				Str("host_id", c.HostID.String()).
				Msg("failed to send container.remove during upgrade")
		}

		if err := u.store.UpdateContainerState(ctx, c.ID, models.ContainerStopping); err != nil {
			return fmt.Errorf("updating container %s state to stopping: %w", c.ID, err)
		}
	}

	return nil
}
