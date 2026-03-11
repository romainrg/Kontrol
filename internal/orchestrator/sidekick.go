package orchestrator

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
)

// SidekickManager handles sidekick co-scheduling: sidekick containers must
// always run on the same host as their primary service's containers.
type SidekickManager struct {
	store  store.Store
	logger zerolog.Logger
}

// NewSidekickManager creates a new SidekickManager.
func NewSidekickManager(store store.Store, logger zerolog.Logger) *SidekickManager {
	return &SidekickManager{
		store:  store,
		logger: logger.With().Str("component", "sidekick").Logger(),
	}
}

// GetSidekicks returns all services that are sidekicks of the given primary
// service.
func (sm *SidekickManager) GetSidekicks(ctx context.Context, serviceID uuid.UUID) ([]*models.Service, error) {
	svc, err := sm.store.GetService(ctx, serviceID)
	if err != nil {
		return nil, fmt.Errorf("getting primary service %s: %w", serviceID, err)
	}

	stackServices, err := sm.store.ListServicesByStack(ctx, svc.StackID)
	if err != nil {
		return nil, fmt.Errorf("listing services in stack %s: %w", svc.StackID, err)
	}

	var sidekicks []*models.Service
	for _, s := range stackServices {
		if s.IsSidekick && s.SidekickOf != nil && *s.SidekickOf == serviceID {
			sidekicks = append(sidekicks, s)
		}
	}

	sm.logger.Debug().
		Str("service_id", serviceID.String()).
		Int("sidekick_count", len(sidekicks)).
		Msg("found sidekicks for service")

	return sidekicks, nil
}

// EnsureCoLocation verifies that the sidekick service has a container running
// on the same host as the primary container. If no such container exists one
// is created (in the store with state=starting). The caller (typically the
// reconciler) is responsible for sending the actual create command to the agent.
func (sm *SidekickManager) EnsureCoLocation(
	ctx context.Context,
	primaryContainer *models.Container,
	sidekickService *models.Service,
) error {
	if !sidekickService.IsSidekick {
		return fmt.Errorf("service %s is not a sidekick", sidekickService.ID)
	}

	sidekickContainers, err := sm.store.ListContainersByService(ctx, sidekickService.ID)
	if err != nil {
		return fmt.Errorf("listing sidekick containers for service %s: %w", sidekickService.ID, err)
	}

	// Check if a sidekick container already exists on the primary container's
	// host and is still alive (running or starting).
	for _, sc := range sidekickContainers {
		if sc.HostID == primaryContainer.HostID &&
			(sc.State == models.ContainerRunning || sc.State == models.ContainerStarting) {
			sm.logger.Debug().
				Str("service_id", sidekickService.ID.String()).
				Str("container_id", sc.ID.String()).
				Str("host_id", primaryContainer.HostID.String()).
				Msg("sidekick already co-located")
			return nil
		}
	}

	// No co-located container found — create one.
	containerID := uuid.New()
	container := &models.Container{
		ID:          containerID,
		ServiceID:   sidekickService.ID,
		HostID:      primaryContainer.HostID,
		Name:        fmt.Sprintf("%s-%s", sidekickService.Name, containerID.String()[:8]),
		State:       models.ContainerStarting,
		HealthState: models.HealthInitializing,
		Image:       sidekickService.Image,
		Ports:       sidekickService.Ports,
		Env:         sidekickService.Environment,
		Labels:      sidekickService.Labels,
	}

	if err := sm.store.CreateContainer(ctx, container); err != nil {
		return fmt.Errorf("creating co-located sidekick container: %w", err)
	}

	sm.logger.Info().
		Str("service_id", sidekickService.ID.String()).
		Str("container_id", containerID.String()).
		Str("host_id", primaryContainer.HostID.String()).
		Msg("created co-located sidekick container")

	return nil
}
