import { useAuthStore } from '@/store/auth'
import type {
  Environment,
  CreateEnvironmentRequest,
  UpdateEnvironmentRequest,
  Host,
  CreateHostRequest,
  CreateHostResponse,
  Stack,
  CreateStackRequest,
  Service,
  CreateServiceRequest,
  Container,
  Volume,
  CreateVolumeRequest,
  Network,
  CreateNetworkRequest,
  Secret,
  CreateSecretRequest,
  Registry,
  CreateRegistryRequest,
  Event,
  LoginRequest,
  LoginResponse,
  User,
  EnvironmentMember,
  CatalogTemplate,
} from './types'

const BASE_URL = '/v1'

class APIError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
    this.name = 'APIError'
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const token = useAuthStore.getState().token

  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options.headers as Record<string, string>) || {}),
  }

  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const response = await fetch(`${BASE_URL}${path}`, {
    ...options,
    headers,
  })

  if (response.status === 401) {
    useAuthStore.getState().logout()
    throw new APIError(401, 'Unauthorized')
  }

  if (!response.ok) {
    const body = await response.json().catch(() => ({ error: 'Unknown error' }))
    throw new APIError(response.status, body.error || body.message || 'Request failed')
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json()
}

function get<T>(path: string): Promise<T> {
  return request<T>(path, { method: 'GET' })
}

function post<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    body: body ? JSON.stringify(body) : undefined,
  })
}

function put<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'PUT',
    body: body ? JSON.stringify(body) : undefined,
  })
}

function del<T>(path: string): Promise<T> {
  return request<T>(path, { method: 'DELETE' })
}

// --- Auth ---

export const auth = {
  login: (data: LoginRequest) => post<LoginResponse>('/auth/login', data),
  logout: () => post<void>('/auth/logout'),
  me: () => get<User>('/auth/me'),
}

// --- Environments ---

export const environments = {
  list: () => get<Environment[]>('/environments'),
  get: (id: string) => get<Environment>(`/environments/${id}`),
  create: (data: CreateEnvironmentRequest) => post<Environment>('/environments', data),
  update: (id: string, data: UpdateEnvironmentRequest) => put<Environment>(`/environments/${id}`, data),
  delete: (id: string) => del<void>(`/environments/${id}`),
  listMembers: (envId: string) => get<EnvironmentMember[]>(`/environments/${envId}/members`),
  addMember: (envId: string, userId: string, role: string) =>
    post<EnvironmentMember>(`/environments/${envId}/members`, { user_id: userId, role }),
  removeMember: (envId: string, userId: string) =>
    del<void>(`/environments/${envId}/members/${userId}`),
}

// --- Hosts ---

export const hosts = {
  list: (envId: string) => get<Host[]>(`/environments/${envId}/hosts`),
  get: (hostId: string) => get<Host>(`/hosts/${hostId}`),
  create: (data: CreateHostRequest) => post<CreateHostResponse>('/hosts', data),
  delete: (hostId: string) => del<void>(`/hosts/${hostId}`),
  updateLabels: (hostId: string, labels: Record<string, string>) =>
    put<Host>(`/hosts/${hostId}/labels`, { labels }),
  activate: (hostId: string) => post<Host>(`/hosts/${hostId}/activate`),
  deactivate: (hostId: string) => post<Host>(`/hosts/${hostId}/deactivate`),
}

// --- Stacks ---

export const stacks = {
  list: (envId: string) => get<Stack[]>(`/environments/${envId}/stacks`),
  get: (stackId: string) => get<Stack>(`/stacks/${stackId}`),
  create: (data: CreateStackRequest) => post<Stack>('/stacks', data),
  update: (stackId: string, data: Partial<Stack>) => put<Stack>(`/stacks/${stackId}`, data),
  delete: (stackId: string) => del<void>(`/stacks/${stackId}`),
  start: (stackId: string) => post<Stack>(`/stacks/${stackId}/start`),
  stop: (stackId: string) => post<Stack>(`/stacks/${stackId}/stop`),
}

// --- Services ---

export const services = {
  list: (envId: string) => get<Service[]>(`/environments/${envId}/services`),
  listByStack: (stackId: string) => get<Service[]>(`/stacks/${stackId}/services`),
  get: (serviceId: string) => get<Service>(`/services/${serviceId}`),
  create: (data: CreateServiceRequest) => post<Service>('/services', data),
  update: (serviceId: string, data: Partial<Service>) => put<Service>(`/services/${serviceId}`, data),
  delete: (serviceId: string) => del<void>(`/services/${serviceId}`),
  scale: (serviceId: string, desiredScale: number) =>
    post<Service>(`/services/${serviceId}/scale`, { desired_scale: desiredScale }),
  upgrade: (serviceId: string, image: string) =>
    post<Service>(`/services/${serviceId}/upgrade`, { image }),
  rollback: (serviceId: string) => post<Service>(`/services/${serviceId}/rollback`),
  finishUpgrade: (serviceId: string) => post<Service>(`/services/${serviceId}/finishupgrade`),
}

// --- Containers ---

export const containers = {
  list: (envId: string) => get<Container[]>(`/environments/${envId}/containers`),
  listByService: (serviceId: string) => get<Container[]>(`/services/${serviceId}/containers`),
  listByHost: (hostId: string) => get<Container[]>(`/hosts/${hostId}/containers`),
  get: (containerId: string) => get<Container>(`/containers/${containerId}`),
  stop: (containerId: string) => post<void>(`/containers/${containerId}/stop`),
  restart: (containerId: string) => post<void>(`/containers/${containerId}/restart`),
  delete: (containerId: string) => del<void>(`/containers/${containerId}`),
}

// --- Volumes ---

export const volumes = {
  list: (envId: string) => get<Volume[]>(`/environments/${envId}/volumes`),
  get: (volumeId: string) => get<Volume>(`/volumes/${volumeId}`),
  create: (data: CreateVolumeRequest) => post<Volume>('/volumes', data),
  delete: (volumeId: string) => del<void>(`/volumes/${volumeId}`),
}

// --- Networks ---

export const networks = {
  list: (envId: string) => get<Network[]>(`/environments/${envId}/networks`),
  get: (networkId: string) => get<Network>(`/networks/${networkId}`),
  create: (data: CreateNetworkRequest) => post<Network>('/networks', data),
  delete: (networkId: string) => del<void>(`/networks/${networkId}`),
}

// --- Secrets ---

export const secrets = {
  list: (envId: string) => get<Secret[]>(`/environments/${envId}/secrets`),
  get: (secretId: string) => get<Secret>(`/secrets/${secretId}`),
  create: (data: CreateSecretRequest) => post<Secret>('/secrets', data),
  update: (secretId: string, value: string) => put<Secret>(`/secrets/${secretId}`, { value }),
  delete: (secretId: string) => del<void>(`/secrets/${secretId}`),
}

// --- Registries ---

export const registries = {
  list: (envId: string) => get<Registry[]>(`/environments/${envId}/registries`),
  get: (registryId: string) => get<Registry>(`/registries/${registryId}`),
  create: (data: CreateRegistryRequest) => post<Registry>('/registries', data),
  delete: (registryId: string) => del<void>(`/registries/${registryId}`),
}

// --- Events ---

export const events = {
  list: (envId: string, page = 1, limit = 50) =>
    get<Event[]>(`/environments/${envId}/events?page=${page}&limit=${limit}`),
}

// --- Catalog ---

export const catalog = {
  list: () => get<CatalogTemplate[]>('/catalog'),
  get: (templateId: string) => get<CatalogTemplate>(`/catalog/${templateId}`),
  deploy: (templateId: string, envId: string, stackName: string) =>
    post<Stack>('/catalog/deploy', { template_id: templateId, environment_id: envId, stack_name: stackName }),
}

// --- WebSocket ---

export function createWebSocket(envId: string): WebSocket {
  const token = useAuthStore.getState().token
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host
  return new WebSocket(`${protocol}//${host}/v1/subscribe?environment_id=${envId}&token=${token}`)
}

export const api = {
  auth,
  environments,
  hosts,
  stacks,
  services,
  containers,
  volumes,
  networks,
  secrets,
  registries,
  events,
  catalog,
  createWebSocket,
}

export default api
