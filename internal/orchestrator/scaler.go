package orchestrator

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/store"
)

// Scaler provides explicit scale operations on services. It updates the
// desired scale in the store; the Reconciler takes care of actually creating
// or removing containers.
type Scaler struct {
	store      store.Store
	reconciler *Reconciler
	eventBus   events.Bus
	logger     zerolog.Logger
}

// NewScaler creates a new Scaler.
func NewScaler(
	store store.Store,
	reconciler *Reconciler,
	eventBus events.Bus,
	logger zerolog.Logger,
) *Scaler {
	return &Scaler{
		store:      store,
		reconciler: reconciler,
		eventBus:   eventBus,
		logger:     logger.With().Str("component", "scaler").Logger(),
	}
}

// Scale sets the desired scale for a service. The reconciler will converge
// the actual container count toward this value on its next tick.
func (s *Scaler) Scale(ctx context.Context, serviceID uuid.UUID, desiredScale int) error {
	if desiredScale < 0 {
		return fmt.Errorf("desired scale must be >= 0, got %d", desiredScale)
	}

	svc, err := s.store.GetService(ctx, serviceID)
	if err != nil {
		return fmt.Errorf("getting service %s: %w", serviceID, err)
	}

	s.logger.Info().
		Str("service_id", serviceID.String()).
		Int("old_scale", svc.DesiredScale).
		Int("new_scale", desiredScale).
		Msg("updating service desired scale")

	if err := s.store.UpdateServiceScale(ctx, serviceID, desiredScale); err != nil {
		return fmt.Errorf("updating desired scale for service %s: %w", serviceID, err)
	}

	return nil
}

// GetScaleStatus returns the desired and current scale for a service.
func (s *Scaler) GetScaleStatus(ctx context.Context, serviceID uuid.UUID) (desired int, current int, err error) {
	svc, err := s.store.GetService(ctx, serviceID)
	if err != nil {
		return 0, 0, fmt.Errorf("getting service %s: %w", serviceID, err)
	}

	running, err := s.store.CountContainersByService(ctx, serviceID)
	if err != nil {
		return 0, 0, fmt.Errorf("counting containers for service %s: %w", serviceID, err)
	}

	return svc.DesiredScale, running, nil
}
