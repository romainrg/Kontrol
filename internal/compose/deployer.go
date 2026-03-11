package compose

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

// Deployer handles deploying compose files into Kontrol stacks and services.
type Deployer struct {
	store    store.Store
	eventBus events.Bus
	logger   zerolog.Logger
}

// NewDeployer creates a new Deployer.
func NewDeployer(s store.Store, eventBus events.Bus, logger zerolog.Logger) *Deployer {
	return &Deployer{
		store:    s,
		eventBus: eventBus,
		logger:   logger.With().Str("component", "deployer").Logger(),
	}
}

// Deploy parses docker-compose and kontrol-compose files, creates or updates
// the stack and its services. The reconciler handles actual container creation.
func (d *Deployer) Deploy(
	ctx context.Context,
	envID uuid.UUID,
	stackName string,
	dockerComposeData, kontrolComposeData []byte,
) (*models.Stack, error) {
	// Parse docker-compose
	dc, err := ParseDockerCompose(dockerComposeData)
	if err != nil {
		return nil, fmt.Errorf("parsing docker-compose: %w", err)
	}

	// Parse optional kontrol-compose
	var kc *KontrolFile
	if len(kontrolComposeData) > 0 {
		kc, err = ParseKontrolCompose(kontrolComposeData)
		if err != nil {
			return nil, fmt.Errorf("parsing kontrol-compose: %w", err)
		}
	}

	// Find or create stack
	stack, err := d.findOrCreateStack(ctx, envID, stackName, dockerComposeData, kontrolComposeData)
	if err != nil {
		return nil, fmt.Errorf("creating stack: %w", err)
	}

	d.logger.Info().
		Str("stack_id", stack.ID.String()).
		Str("stack_name", stackName).
		Int("services", len(dc.Services)).
		Msg("deploying stack")

	// Create/update services
	for svcName, composeSvc := range dc.Services {
		var kontrolSvc *KontrolService
		if kc != nil {
			if ks, ok := kc.Services[svcName]; ok {
				kontrolSvc = &ks
			}
		}

		if err := d.deployService(ctx, stack.ID, svcName, composeSvc, kontrolSvc); err != nil {
			return nil, fmt.Errorf("deploying service %q: %w", svcName, err)
		}
	}

	// Publish deployment event
	d.eventBus.Publish(events.Message{
		Type:      "stack.deploy",
		Timestamp: time.Now(),
	})

	return stack, nil
}

func (d *Deployer) findOrCreateStack(
	ctx context.Context,
	envID uuid.UUID,
	stackName string,
	dockerComposeData, kontrolComposeData []byte,
) (*models.Stack, error) {
	// Try to find existing stack
	stacks, err := d.store.ListStacksByEnvironment(ctx, envID)
	if err != nil {
		return nil, fmt.Errorf("listing stacks: %w", err)
	}

	for _, st := range stacks {
		if st.Name == stackName && st.State != models.StackRemoved {
			// Update existing stack
			st.DockerCompose = string(dockerComposeData)
			st.KontrolCompose = string(kontrolComposeData)
			st.UpdatedAt = time.Now()
			if err := d.store.UpdateStack(ctx, st); err != nil {
				return nil, fmt.Errorf("updating stack: %w", err)
			}
			d.logger.Info().Str("stack_id", st.ID.String()).Msg("updated existing stack")
			return st, nil
		}
	}

	// Create new stack
	stack := &models.Stack{
		ID:             uuid.New(),
		EnvironmentID:  envID,
		Name:           stackName,
		State:          models.StackActive,
		DockerCompose:  string(dockerComposeData),
		KontrolCompose: string(kontrolComposeData),
	}

	if err := d.store.CreateStack(ctx, stack); err != nil {
		return nil, fmt.Errorf("creating stack: %w", err)
	}

	d.logger.Info().Str("stack_id", stack.ID.String()).Msg("created new stack")
	return stack, nil
}

func (d *Deployer) deployService(
	ctx context.Context,
	stackID uuid.UUID,
	name string,
	composeSvc ComposeService,
	kontrolSvc *KontrolService,
) error {
	// Build the service model from compose + kontrol
	svc := &models.Service{
		ID:       uuid.New(),
		StackID:  stackID,
		Name:     name,
		State:    models.ServiceActive,
		Image:    composeSvc.Image,
	}

	// Default scale
	svc.DesiredScale = 1

	// Parse ports
	for _, portStr := range composeSvc.Ports {
		hostPort, containerPort, protocol, err := ParsePortMapping(portStr)
		if err != nil {
			d.logger.Warn().Err(err).Str("port", portStr).Msg("skipping invalid port mapping")
			continue
		}
		svc.Ports = append(svc.Ports, models.PortMapping{
			HostPort:      hostPort,
			ContainerPort: containerPort,
			Protocol:      protocol,
		})
	}

	// Expose
	svc.Expose = composeSvc.Expose

	// Volumes
	svc.Volumes = composeSvc.Volumes

	// Environment
	if composeSvc.Environment != nil {
		svc.Environment = map[string]string(composeSvc.Environment)
	} else {
		svc.Environment = make(map[string]string)
	}

	// Labels
	if composeSvc.Labels != nil {
		svc.Labels = map[string]string(composeSvc.Labels)
	} else {
		svc.Labels = make(map[string]string)
	}

	// Network mode
	if composeSvc.NetworkMode != "" {
		svc.NetworkMode = composeSvc.NetworkMode
	} else {
		svc.NetworkMode = "managed"
	}

	// Default upgrade strategy
	svc.UpgradeStrategy = models.UpgradeStrategy{
		BatchSize:  1,
		IntervalMS: 2000,
		StartFirst: false,
	}

	// Apply kontrol-compose overrides
	if kontrolSvc != nil {
		if kontrolSvc.Scale > 0 {
			svc.DesiredScale = kontrolSvc.Scale
		}

		if kontrolSvc.UpgradeStrategy != nil {
			if kontrolSvc.UpgradeStrategy.BatchSize > 0 {
				svc.UpgradeStrategy.BatchSize = kontrolSvc.UpgradeStrategy.BatchSize
			}
			if kontrolSvc.UpgradeStrategy.IntervalMS > 0 {
				svc.UpgradeStrategy.IntervalMS = kontrolSvc.UpgradeStrategy.IntervalMS
			}
			svc.UpgradeStrategy.StartFirst = kontrolSvc.UpgradeStrategy.StartFirst
		}

		if kontrolSvc.HealthCheck != nil {
			svc.HealthCheck = &models.HealthCheck{
				Port:               kontrolSvc.HealthCheck.Port,
				Protocol:           kontrolSvc.HealthCheck.Protocol,
				Path:               kontrolSvc.HealthCheck.Path,
				IntervalMS:         kontrolSvc.HealthCheck.IntervalMS,
				TimeoutMS:          kontrolSvc.HealthCheck.TimeoutMS,
				HealthyThreshold:   kontrolSvc.HealthCheck.HealthyThreshold,
				UnhealthyThreshold: kontrolSvc.HealthCheck.UnhealthyThreshold,
				Strategy:           kontrolSvc.HealthCheck.Strategy,
			}
		}

		for _, rule := range kontrolSvc.SchedulingRules {
			svc.SchedulingRules = append(svc.SchedulingRules, models.SchedulingRule{
				Type:     rule.Type,
				Operator: rule.Operator,
				Field:    rule.Field,
				Value:    rule.Value,
			})
		}

		// Merge labels
		for k, v := range kontrolSvc.Labels {
			svc.Labels[k] = v
		}

		svc.IsLB = kontrolSvc.IsLB
		if kontrolSvc.LBConfig != nil {
			svc.LBConfig = &models.LBConfig{
				SSLTermination: kontrolSvc.LBConfig.SSLTermination,
			}
			for _, rule := range kontrolSvc.LBConfig.PortRules {
				svc.LBConfig.PortRules = append(svc.LBConfig.PortRules, models.LBPortRule{
					SourcePort: rule.SourcePort,
					TargetPort: rule.TargetPort,
					Protocol:   rule.Protocol,
					Service:    rule.Service,
					Hostname:   rule.Hostname,
					Path:       rule.Path,
				})
			}
		}

		// sidekick_of is stored as a reference; for now we leave it nil
		// since it requires resolving the parent service UUID.
		if kontrolSvc.SidekickOf != "" {
			svc.IsSidekick = true
		}
	}

	// Ensure slices are non-nil for JSON marshaling
	if svc.Ports == nil {
		svc.Ports = []models.PortMapping{}
	}
	if svc.Expose == nil {
		svc.Expose = []string{}
	}
	if svc.Volumes == nil {
		svc.Volumes = []string{}
	}
	if svc.Links == nil {
		svc.Links = []models.ServiceLink{}
	}
	if svc.SchedulingRules == nil {
		svc.SchedulingRules = []models.SchedulingRule{}
	}
	if svc.ExternalIPs == nil {
		svc.ExternalIPs = []string{}
	}

	// Check if service already exists (update vs create)
	existingServices, err := d.store.ListServicesByStack(ctx, stackID)
	if err != nil {
		return fmt.Errorf("listing existing services: %w", err)
	}

	for _, existing := range existingServices {
		if existing.Name == name {
			// Update existing service
			svc.ID = existing.ID
			svc.CreatedAt = existing.CreatedAt
			svc.CurrentScale = existing.CurrentScale
			if existing.Image != svc.Image {
				svc.PreviousImage = existing.Image
			}
			if err := d.store.UpdateService(ctx, svc); err != nil {
				return fmt.Errorf("updating service: %w", err)
			}
			d.logger.Info().Str("service", name).Msg("updated service")
			return nil
		}
	}

	// Create new service
	if err := d.store.CreateService(ctx, svc); err != nil {
		return fmt.Errorf("creating service: %w", err)
	}
	d.logger.Info().Str("service", name).Msg("created service")

	return nil
}
