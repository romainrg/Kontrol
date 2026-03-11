// --- Environments ---

export type EnvironmentState = 'active' | 'inactive' | 'removed'

export interface Environment {
  id: string
  name: string
  description?: string
  state: EnvironmentState
  orchestration: string
  created_at: string
  updated_at: string
}

export interface CreateEnvironmentRequest {
  name: string
  description?: string
  orchestration?: string
}

export interface UpdateEnvironmentRequest {
  name?: string
  description?: string
  state?: EnvironmentState
  orchestration?: string
}

// --- Hosts ---

export type AgentState = 'active' | 'inactive' | 'disconnected' | 'reconnecting'

export interface Host {
  id: string
  environment_id: string
  name: string
  ip: string
  agent_state: AgentState
  cpu_total: number
  mem_total_mb: number
  disk_total_gb: number
  cpu_used: number
  mem_used_mb: number
  disk_used_gb: number
  labels: Record<string, string>
  docker_version?: string
  os?: string
  kernel?: string
  last_seen_at?: string
  created_at: string
}

export interface CreateHostRequest {
  environment_id: string
  name: string
}

export interface CreateHostResponse {
  host: Host
  registration_token: string
}

// --- Stacks ---

export type StackState = 'active' | 'inactive' | 'upgrading' | 'error' | 'removed'

export interface Stack {
  id: string
  environment_id: string
  name: string
  state: StackState
  description?: string
  docker_compose?: string
  kontrol_compose?: string
  created_at: string
  updated_at: string
}

export interface CreateStackRequest {
  environment_id: string
  name: string
  description?: string
  docker_compose?: string
  kontrol_compose?: string
}

// --- Services ---

export type ServiceState = 'active' | 'inactive' | 'upgrading' | 'upgraded' | 'error' | 'removed'

export interface HealthCheck {
  port: number
  protocol: string
  path?: string
  interval_ms: number
  timeout_ms: number
  healthy_threshold: number
  unhealthy_threshold: number
  strategy: string
}

export interface UpgradeStrategy {
  batch_size: number
  interval_ms: number
  start_first: boolean
}

export interface SchedulingRule {
  type: string
  operator: string
  field: string
  value: string
}

export interface PortMapping {
  host: number
  container: number
  proto: string
}

export interface ServiceLink {
  service_id: string
  alias: string
}

export interface LBPortRule {
  source_port: number
  target_port: number
  protocol: string
  service: string
  hostname?: string
  path?: string
}

export interface LBConfig {
  port_rules: LBPortRule[]
  ssl_termination: boolean
}

export interface Service {
  id: string
  stack_id: string
  name: string
  state: ServiceState
  image: string
  desired_scale: number
  current_scale: number
  ports: PortMapping[]
  expose: string[]
  network_mode: string
  volumes: string[]
  environment: Record<string, string>
  labels: Record<string, string>
  links: ServiceLink[]
  health_check?: HealthCheck
  upgrade_strategy: UpgradeStrategy
  scheduling_rules: SchedulingRule[]
  sidekick_of?: string
  is_sidekick: boolean
  is_lb: boolean
  lb_config?: LBConfig
  is_external: boolean
  external_ips: string[]
  is_alias: boolean
  previous_image?: string
  upgrade_state?: string
  created_at: string
  updated_at: string
}

export interface CreateServiceRequest {
  stack_id: string
  name: string
  image: string
  desired_scale?: number
  ports?: PortMapping[]
  environment?: Record<string, string>
  labels?: Record<string, string>
  volumes?: string[]
  health_check?: HealthCheck
}

// --- Containers ---

export type ContainerState = 'running' | 'stopped' | 'starting' | 'stopping' | 'error' | 'restarting'
export type HealthState = 'healthy' | 'unhealthy' | 'initializing' | 'unknown'

export interface Container {
  id: string
  service_id: string
  host_id: string
  docker_id?: string
  name: string
  state: ContainerState
  health_state: HealthState
  image: string
  overlay_ip?: string
  ports: PortMapping[]
  env: Record<string, string>
  labels: Record<string, string>
  restart_count: number
  exit_code?: number
  started_at?: string
  finished_at?: string
  created_at: string
}

// --- Volumes ---

export interface Volume {
  id: string
  environment_id: string
  name: string
  driver: string
  driver_opts: Record<string, string>
  labels: Record<string, string>
  created_at: string
}

export interface CreateVolumeRequest {
  environment_id: string
  name: string
  driver?: string
  driver_opts?: Record<string, string>
  labels?: Record<string, string>
}

// --- Networks ---

export interface Network {
  id: string
  environment_id: string
  name: string
  driver: string
  subnet?: string
  gateway?: string
  internal: boolean
  labels: Record<string, string>
  created_at: string
}

export interface CreateNetworkRequest {
  environment_id: string
  name: string
  driver?: string
  subnet?: string
  gateway?: string
  internal?: boolean
  labels?: Record<string, string>
}

// --- Secrets ---

export interface Secret {
  id: string
  environment_id: string
  name: string
  type: string
  created_at: string
  rotated_at?: string
}

export interface CreateSecretRequest {
  environment_id: string
  name: string
  value: string
  type: string
}

// --- Registries ---

export interface Registry {
  id: string
  environment_id: string
  name: string
  server_address: string
  username?: string
  is_default: boolean
  created_at: string
}

export interface CreateRegistryRequest {
  environment_id: string
  name: string
  server_address: string
  username?: string
  password?: string
  is_default?: boolean
}

// --- Events ---

export interface Event {
  id: string
  environment_id: string
  resource_type: string
  resource_id: string
  action: string
  state?: string
  message?: string
  actor: string
  created_at: string
}

// --- Users & RBAC ---

export interface User {
  id: string
  login: string
  display_name?: string
  email?: string
  is_admin: boolean
  auth_provider: string
  external_id?: string
  created_at: string
}

export type MemberRole = 'owner' | 'member' | 'restricted' | 'read-only'

export interface EnvironmentMember {
  environment_id: string
  user_id: string
  role: MemberRole
}

export interface APIKey {
  id: string
  environment_id: string
  name: string
  access_key: string
  created_at: string
  last_used_at?: string
}

// --- Auth ---

export interface LoginRequest {
  login: string
  password: string
}

export interface LoginResponse {
  token: string
  user: User
}

// --- WebSocket ---

export interface WSMessage {
  type: string
  reply_to?: string
  data?: unknown
  success?: boolean
  timestamp: string
}

// --- Catalog ---

export interface CatalogTemplate {
  id: string
  name: string
  description: string
  version: string
  category: string
  icon_url?: string
  docker_compose: string
  kontrol_compose?: string
}
