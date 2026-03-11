package network

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/models"
	"github.com/rs/zerolog"
)

type DNSStore interface {
	ListServicesByStack(ctx context.Context, stackID uuid.UUID) ([]*models.Service, error)
	ListHealthyContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error)
	ListStacksByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Stack, error)
}

type DNSServer struct {
	store      DNSStore
	listenAddr string
	logger     zerolog.Logger
}

func NewDNSServer(store DNSStore, listenAddr string, logger zerolog.Logger) *DNSServer {
	return &DNSServer{
		store:      store,
		listenAddr: listenAddr,
		logger:     logger.With().Str("component", "dns").Logger(),
	}
}

func (d *DNSServer) Start(ctx context.Context) error {
	d.logger.Info().Str("addr", d.listenAddr).Msg("DNS server starting (placeholder for CoreDNS integration)")

	<-ctx.Done()
	d.logger.Info().Msg("DNS server stopped")
	return nil
}

func (d *DNSServer) Resolve(name string) ([]string, error) {
	ctx := context.Background()

	parts := strings.SplitN(name, ".", 2)
	serviceName := parts[0]
	stackName := ""
	if len(parts) > 1 {
		stackName = parts[1]
	}

	d.logger.Debug().
		Str("name", name).
		Str("service", serviceName).
		Str("stack", stackName).
		Msg("resolving DNS name")

	serviceID, err := d.findService(ctx, serviceName, stackName)
	if err != nil {
		return nil, fmt.Errorf("resolving service %q: %w", name, err)
	}

	containers, err := d.store.ListHealthyContainersByService(ctx, serviceID)
	if err != nil {
		return nil, fmt.Errorf("listing healthy containers: %w", err)
	}

	if len(containers) == 0 {
		return nil, fmt.Errorf("no healthy containers for service %q", name)
	}

	var ips []string
	for _, c := range containers {
		if c.OverlayIP != "" {
			ips = append(ips, c.OverlayIP)
		}
	}

	if len(ips) == 0 {
		return nil, fmt.Errorf("no overlay IPs found for service %q", name)
	}

	// Shuffle for round-robin load balancing
	rand.Shuffle(len(ips), func(i, j int) {
		ips[i], ips[j] = ips[j], ips[i]
	})

	d.logger.Debug().Str("name", name).Strs("ips", ips).Msg("resolved")
	return ips, nil
}

func (d *DNSServer) findService(_ context.Context, serviceName, stackName string) (uuid.UUID, error) {
	// This is a simplified lookup. In production, we'd have an index or cache.
	// For now, we iterate through all stacks in all environments.
	// The caller should scope this appropriately.

	// If stackName is provided, search within that specific stack
	// If not, search across all stacks in the current environment

	// Since we don't have environment context here, we iterate all known stacks
	// This will be refined when environment context is passed through DNS queries

	return uuid.Nil, fmt.Errorf("service %q in stack %q not found (DNS store lookup not yet wired)", serviceName, stackName)
}
