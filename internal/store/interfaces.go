package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/kontrol-sh/kontrol/internal/models"
)

type Store interface {
	EnvironmentStore
	HostStore
	StackStore
	ServiceStore
	ContainerStore
	VolumeStore
	NetworkStore
	SecretStore
	RegistryStore
	EventStore
	UserStore
	APIKeyStore
}

type EnvironmentStore interface {
	CreateEnvironment(ctx context.Context, env *models.Environment) error
	GetEnvironment(ctx context.Context, id uuid.UUID) (*models.Environment, error)
	ListEnvironments(ctx context.Context) ([]*models.Environment, error)
	UpdateEnvironment(ctx context.Context, env *models.Environment) error
	DeleteEnvironment(ctx context.Context, id uuid.UUID) error
}

type HostStore interface {
	CreateHost(ctx context.Context, host *models.Host) error
	GetHost(ctx context.Context, id uuid.UUID) (*models.Host, error)
	GetHostByToken(ctx context.Context, token string) (*models.Host, error)
	ListHostsByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Host, error)
	ListActiveHosts(ctx context.Context, envID uuid.UUID) ([]*models.Host, error)
	UpdateHost(ctx context.Context, host *models.Host) error
	UpdateHostHeartbeat(ctx context.Context, id uuid.UUID, cpuUsed float64, memUsedMB, diskUsedGB int) error
	DeleteHost(ctx context.Context, id uuid.UUID) error
}

type StackStore interface {
	CreateStack(ctx context.Context, stack *models.Stack) error
	GetStack(ctx context.Context, id uuid.UUID) (*models.Stack, error)
	ListStacksByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Stack, error)
	UpdateStack(ctx context.Context, stack *models.Stack) error
	DeleteStack(ctx context.Context, id uuid.UUID) error
}

type ServiceStore interface {
	CreateService(ctx context.Context, svc *models.Service) error
	GetService(ctx context.Context, id uuid.UUID) (*models.Service, error)
	ListServicesByStack(ctx context.Context, stackID uuid.UUID) ([]*models.Service, error)
	ListServicesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Service, error)
	ListServicesInEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Service, error)
	UpdateService(ctx context.Context, svc *models.Service) error
	UpdateServiceScale(ctx context.Context, id uuid.UUID, desiredScale int) error
	UpdateServiceState(ctx context.Context, id uuid.UUID, state models.ServiceState) error
	DeleteService(ctx context.Context, id uuid.UUID) error
}

type ContainerStore interface {
	CreateContainer(ctx context.Context, ctr *models.Container) error
	GetContainer(ctx context.Context, id uuid.UUID) (*models.Container, error)
	ListContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error)
	ListContainersByHost(ctx context.Context, hostID uuid.UUID) ([]*models.Container, error)
	ListContainersByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Container, error)
	ListHealthyContainersByService(ctx context.Context, serviceID uuid.UUID) ([]*models.Container, error)
	UpdateContainer(ctx context.Context, ctr *models.Container) error
	UpdateContainerState(ctx context.Context, id uuid.UUID, state models.ContainerState) error
	UpdateContainerHealth(ctx context.Context, id uuid.UUID, health models.HealthState) error
	DeleteContainer(ctx context.Context, id uuid.UUID) error
	CountContainersByService(ctx context.Context, serviceID uuid.UUID) (int, error)
	CountRunningContainersByHost(ctx context.Context, hostID uuid.UUID) (int, error)
}

type VolumeStore interface {
	CreateVolume(ctx context.Context, vol *models.Volume) error
	GetVolume(ctx context.Context, id uuid.UUID) (*models.Volume, error)
	ListVolumesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Volume, error)
	DeleteVolume(ctx context.Context, id uuid.UUID) error
}

type NetworkStore interface {
	CreateNetwork(ctx context.Context, net *models.Network) error
	GetNetwork(ctx context.Context, id uuid.UUID) (*models.Network, error)
	ListNetworksByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Network, error)
	DeleteNetwork(ctx context.Context, id uuid.UUID) error
}

type SecretStore interface {
	CreateSecret(ctx context.Context, secret *models.Secret) error
	GetSecret(ctx context.Context, id uuid.UUID) (*models.Secret, error)
	ListSecretsByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Secret, error)
	UpdateSecret(ctx context.Context, secret *models.Secret) error
	DeleteSecret(ctx context.Context, id uuid.UUID) error
}

type RegistryStore interface {
	CreateRegistry(ctx context.Context, reg *models.Registry) error
	GetRegistry(ctx context.Context, id uuid.UUID) (*models.Registry, error)
	ListRegistriesByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.Registry, error)
	DeleteRegistry(ctx context.Context, id uuid.UUID) error
}

type EventStore interface {
	CreateEvent(ctx context.Context, evt *models.Event) error
	ListEventsByEnvironment(ctx context.Context, envID uuid.UUID, page, limit int) ([]*models.Event, error)
}

type UserStore interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByLogin(ctx context.Context, login string) (*models.User, error)
	ListUsers(ctx context.Context) ([]*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error

	AddEnvironmentMember(ctx context.Context, member *models.EnvironmentMember) error
	ListEnvironmentMembers(ctx context.Context, envID uuid.UUID) ([]*models.EnvironmentMember, error)
	GetEnvironmentMember(ctx context.Context, envID, userID uuid.UUID) (*models.EnvironmentMember, error)
	RemoveEnvironmentMember(ctx context.Context, envID, userID uuid.UUID) error
}

type APIKeyStore interface {
	CreateAPIKey(ctx context.Context, key *models.APIKey) error
	GetAPIKeyByAccessKey(ctx context.Context, accessKey string) (*models.APIKey, error)
	ListAPIKeysByEnvironment(ctx context.Context, envID uuid.UUID) ([]*models.APIKey, error)
	DeleteAPIKey(ctx context.Context, id uuid.UUID) error
	TouchAPIKey(ctx context.Context, id uuid.UUID) error
}
