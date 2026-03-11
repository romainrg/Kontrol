package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// --- Environments ---

type EnvironmentState string

const (
	EnvironmentActive   EnvironmentState = "active"
	EnvironmentInactive EnvironmentState = "inactive"
	EnvironmentRemoved  EnvironmentState = "removed"
)

type Environment struct {
	ID            uuid.UUID        `json:"id" db:"id"`
	Name          string           `json:"name" db:"name"`
	Description   string           `json:"description,omitempty" db:"description"`
	State         EnvironmentState `json:"state" db:"state"`
	Orchestration string           `json:"orchestration" db:"orchestration"`
	CreatedAt     time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at" db:"updated_at"`
}

// --- Hosts ---

type AgentState string

const (
	AgentActive       AgentState = "active"
	AgentInactive     AgentState = "inactive"
	AgentDisconnected AgentState = "disconnected"
	AgentReconnecting AgentState = "reconnecting"
)

type Host struct {
	ID                uuid.UUID       `json:"id" db:"id"`
	EnvironmentID     uuid.UUID       `json:"environment_id" db:"environment_id"`
	Name              string          `json:"name" db:"name"`
	IP                string          `json:"ip" db:"ip"`
	AgentState        AgentState      `json:"agent_state" db:"agent_state"`
	CPUTotal          int             `json:"cpu_total" db:"cpu_total"`
	MemTotalMB        int             `json:"mem_total_mb" db:"mem_total_mb"`
	DiskTotalGB       int             `json:"disk_total_gb" db:"disk_total_gb"`
	CPUUsed           float64         `json:"cpu_used" db:"cpu_used"`
	MemUsedMB         int             `json:"mem_used_mb" db:"mem_used_mb"`
	DiskUsedGB        int             `json:"disk_used_gb" db:"disk_used_gb"`
	Labels            json.RawMessage `json:"labels" db:"labels"`
	DockerVersion     string          `json:"docker_version,omitempty" db:"docker_version"`
	OS                string          `json:"os,omitempty" db:"os"`
	Kernel            string          `json:"kernel,omitempty" db:"kernel"`
	RegistrationToken string          `json:"-" db:"registration_token"`
	LastSeenAt        *time.Time      `json:"last_seen_at,omitempty" db:"last_seen_at"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

// --- Stacks ---

type StackState string

const (
	StackActive    StackState = "active"
	StackInactive  StackState = "inactive"
	StackUpgrading StackState = "upgrading"
	StackError     StackState = "error"
	StackRemoved   StackState = "removed"
)

type Stack struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	EnvironmentID   uuid.UUID  `json:"environment_id" db:"environment_id"`
	Name            string     `json:"name" db:"name"`
	State           StackState `json:"state" db:"state"`
	Description     string     `json:"description,omitempty" db:"description"`
	DockerCompose   string     `json:"docker_compose,omitempty" db:"docker_compose"`
	KontrolCompose  string     `json:"kontrol_compose,omitempty" db:"kontrol_compose"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// --- Services ---

type ServiceState string

const (
	ServiceActive    ServiceState = "active"
	ServiceInactive  ServiceState = "inactive"
	ServiceUpgrading ServiceState = "upgrading"
	ServiceUpgraded  ServiceState = "upgraded"
	ServiceError     ServiceState = "error"
	ServiceRemoved   ServiceState = "removed"
)

type HealthCheck struct {
	Port               int    `json:"port"`
	Protocol           string `json:"protocol"` // tcp, http, https
	Path               string `json:"path,omitempty"`
	IntervalMS         int    `json:"interval_ms"`
	TimeoutMS          int    `json:"timeout_ms"`
	HealthyThreshold   int    `json:"healthy_threshold"`
	UnhealthyThreshold int    `json:"unhealthy_threshold"`
	Strategy           string `json:"strategy"` // none, recreate, restart
}

type UpgradeStrategy struct {
	BatchSize  int  `json:"batch_size"`
	IntervalMS int  `json:"interval_ms"`
	StartFirst bool `json:"start_first"`
}

type SchedulingRule struct {
	Type     string `json:"type"`     // affinity, anti-affinity
	Operator string `json:"operator"` // ==, !=, in, not_in
	Field    string `json:"field"`    // host_label, container_label, service, container
	Value    string `json:"value"`
}

type PortMapping struct {
	HostPort      int    `json:"host"`
	ContainerPort int    `json:"container"`
	Protocol      string `json:"proto"`
}

type ServiceLink struct {
	ServiceID uuid.UUID `json:"service_id"`
	Alias     string    `json:"alias"`
}

type LBPortRule struct {
	SourcePort int    `json:"source_port"`
	TargetPort int    `json:"target_port"`
	Protocol   string `json:"protocol"`
	Service    string `json:"service"`
	Hostname   string `json:"hostname,omitempty"`
	Path       string `json:"path,omitempty"`
}

type LBConfig struct {
	PortRules      []LBPortRule `json:"port_rules"`
	SSLTermination bool         `json:"ssl_termination"`
}

type Service struct {
	ID              uuid.UUID        `json:"id" db:"id"`
	StackID         uuid.UUID        `json:"stack_id" db:"stack_id"`
	Name            string           `json:"name" db:"name"`
	State           ServiceState     `json:"state" db:"state"`
	Image           string           `json:"image" db:"image"`
	DesiredScale    int              `json:"desired_scale" db:"desired_scale"`
	CurrentScale    int              `json:"current_scale" db:"current_scale"`
	Ports           []PortMapping    `json:"ports"`
	Expose          []string         `json:"expose"`
	NetworkMode     string           `json:"network_mode" db:"network_mode"`
	Volumes         []string         `json:"volumes"`
	Environment     map[string]string `json:"environment"`
	Labels          map[string]string `json:"labels"`
	Links           []ServiceLink    `json:"links"`
	HealthCheck     *HealthCheck     `json:"health_check,omitempty"`
	UpgradeStrategy UpgradeStrategy  `json:"upgrade_strategy"`
	SchedulingRules []SchedulingRule `json:"scheduling_rules"`
	SidekickOf      *uuid.UUID       `json:"sidekick_of,omitempty" db:"sidekick_of"`
	IsSidekick      bool             `json:"is_sidekick" db:"is_sidekick"`
	IsLB            bool             `json:"is_lb" db:"is_lb"`
	LBConfig        *LBConfig        `json:"lb_config,omitempty"`
	IsExternal      bool             `json:"is_external" db:"is_external"`
	ExternalIPs     []string         `json:"external_ips"`
	IsAlias         bool             `json:"is_alias" db:"is_alias"`
	PreviousImage   string           `json:"previous_image,omitempty" db:"previous_image"`
	UpgradeState    string           `json:"upgrade_state,omitempty" db:"upgrade_state"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

// --- Containers ---

type ContainerState string

const (
	ContainerRunning    ContainerState = "running"
	ContainerStopped    ContainerState = "stopped"
	ContainerStarting   ContainerState = "starting"
	ContainerStopping   ContainerState = "stopping"
	ContainerError      ContainerState = "error"
	ContainerRestarting ContainerState = "restarting"
)

type HealthState string

const (
	HealthHealthy      HealthState = "healthy"
	HealthUnhealthy    HealthState = "unhealthy"
	HealthInitializing HealthState = "initializing"
	HealthUnknown      HealthState = "unknown"
)

type Container struct {
	ID           uuid.UUID         `json:"id" db:"id"`
	ServiceID    uuid.UUID         `json:"service_id" db:"service_id"`
	HostID       uuid.UUID         `json:"host_id" db:"host_id"`
	DockerID     string            `json:"docker_id,omitempty" db:"docker_id"`
	Name         string            `json:"name" db:"name"`
	State        ContainerState    `json:"state" db:"state"`
	HealthState  HealthState       `json:"health_state" db:"health_state"`
	Image        string            `json:"image" db:"image"`
	OverlayIP    string            `json:"overlay_ip,omitempty" db:"overlay_ip"`
	Ports        []PortMapping     `json:"ports"`
	Env          map[string]string `json:"env"`
	Labels       map[string]string `json:"labels"`
	RestartCount int               `json:"restart_count" db:"restart_count"`
	ExitCode     *int              `json:"exit_code,omitempty" db:"exit_code"`
	StartedAt    *time.Time        `json:"started_at,omitempty" db:"started_at"`
	FinishedAt   *time.Time        `json:"finished_at,omitempty" db:"finished_at"`
	CreatedAt    time.Time         `json:"created_at" db:"created_at"`
}

// --- Volumes ---

type Volume struct {
	ID            uuid.UUID         `json:"id" db:"id"`
	EnvironmentID uuid.UUID         `json:"environment_id" db:"environment_id"`
	Name          string            `json:"name" db:"name"`
	Driver        string            `json:"driver" db:"driver"`
	DriverOpts    map[string]string `json:"driver_opts"`
	Labels        map[string]string `json:"labels"`
	CreatedAt     time.Time         `json:"created_at" db:"created_at"`
}

// --- Networks ---

type Network struct {
	ID            uuid.UUID         `json:"id" db:"id"`
	EnvironmentID uuid.UUID         `json:"environment_id" db:"environment_id"`
	Name          string            `json:"name" db:"name"`
	Driver        string            `json:"driver" db:"driver"`
	Subnet        string            `json:"subnet,omitempty" db:"subnet"`
	Gateway       string            `json:"gateway,omitempty" db:"gateway"`
	Internal      bool              `json:"internal" db:"internal"`
	Labels        map[string]string `json:"labels"`
	CreatedAt     time.Time         `json:"created_at" db:"created_at"`
}

// --- Secrets ---

type Secret struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	EnvironmentID uuid.UUID  `json:"environment_id" db:"environment_id"`
	Name          string     `json:"name" db:"name"`
	ValueEncrypted string    `json:"-" db:"value_encrypted"`
	Type          string     `json:"type" db:"type"` // env, file
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	RotatedAt     *time.Time `json:"rotated_at,omitempty" db:"rotated_at"`
}

// --- Registries ---

type Registry struct {
	ID                uuid.UUID `json:"id" db:"id"`
	EnvironmentID     uuid.UUID `json:"environment_id" db:"environment_id"`
	Name              string    `json:"name" db:"name"`
	ServerAddress     string    `json:"server_address" db:"server_address"`
	Username          string    `json:"username,omitempty" db:"username"`
	PasswordEncrypted string    `json:"-" db:"password_encrypted"`
	IsDefault         bool      `json:"is_default" db:"is_default"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// --- Events ---

type Event struct {
	ID            uuid.UUID `json:"id" db:"id"`
	EnvironmentID uuid.UUID `json:"environment_id" db:"environment_id"`
	ResourceType  string    `json:"resource_type" db:"resource_type"`
	ResourceID    uuid.UUID `json:"resource_id" db:"resource_id"`
	Action        string    `json:"action" db:"action"`
	State         string    `json:"state,omitempty" db:"state"`
	Message       string    `json:"message,omitempty" db:"message"`
	Actor         string    `json:"actor" db:"actor"` // user, system, agent
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// --- Users & RBAC ---

type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Login        string    `json:"login" db:"login"`
	PasswordHash string    `json:"-" db:"password_hash"`
	DisplayName  string    `json:"display_name,omitempty" db:"display_name"`
	Email        string    `json:"email,omitempty" db:"email"`
	IsAdmin      bool      `json:"is_admin" db:"is_admin"`
	AuthProvider string    `json:"auth_provider" db:"auth_provider"`
	ExternalID   string    `json:"external_id,omitempty" db:"external_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type MemberRole string

const (
	RoleOwner      MemberRole = "owner"
	RoleMember     MemberRole = "member"
	RoleRestricted MemberRole = "restricted"
	RoleReadOnly   MemberRole = "read-only"
)

type EnvironmentMember struct {
	EnvironmentID uuid.UUID  `json:"environment_id" db:"environment_id"`
	UserID        uuid.UUID  `json:"user_id" db:"user_id"`
	Role          MemberRole `json:"role" db:"role"`
}

type APIKey struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	EnvironmentID uuid.UUID  `json:"environment_id" db:"environment_id"`
	Name          string     `json:"name" db:"name"`
	AccessKey     string     `json:"access_key" db:"access_key"`
	SecretKeyHash string     `json:"-" db:"secret_key_hash"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
}
