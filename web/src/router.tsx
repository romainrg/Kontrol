import {
  createRouter,
  createRoute,
  createRootRoute,
  redirect,
  Outlet,
} from '@tanstack/react-router'
import { useAuthStore } from '@/store/auth'
import { Layout } from '@/components/Layout'
import { LoginPage } from '@/pages/Login'
import { DashboardPage } from '@/pages/Dashboard'
import { StacksPage } from '@/pages/Stacks'
import { StackDetailPage } from '@/pages/StackDetail'
import { ServicesPage } from '@/pages/Services'
import { ContainersPage } from '@/pages/Containers'
import { HostsPage } from '@/pages/Hosts'
import { VolumesPage } from '@/pages/Volumes'
import { NetworksPage } from '@/pages/Networks'
import { SecretsPage } from '@/pages/Secrets'
import { RegistriesPage } from '@/pages/Registries'
import { CatalogPage } from '@/pages/Catalog'
import { SettingsPage } from '@/pages/Settings'

const rootRoute = createRootRoute({
  component: Outlet,
})

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  component: LoginPage,
  beforeLoad: () => {
    const { isAuthenticated, token } = useAuthStore.getState()
    if (isAuthenticated && token) {
      throw redirect({ to: '/' })
    }
  },
})

function authGuard() {
  const { isAuthenticated, token } = useAuthStore.getState()
  if (!isAuthenticated || !token) {
    throw redirect({ to: '/login' })
  }
}

const authenticatedRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'authenticated',
  component: Layout,
  beforeLoad: authGuard,
})

const dashboardRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/',
  component: DashboardPage,
})

const stacksRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/stacks',
  component: StacksPage,
})

const stackDetailRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/stacks/$stackId',
  component: StackDetailPage,
})

const servicesRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/services',
  component: ServicesPage,
})

const containersRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/containers',
  component: ContainersPage,
})

const hostsRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/hosts',
  component: HostsPage,
})

const volumesRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/volumes',
  component: VolumesPage,
})

const networksRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/networks',
  component: NetworksPage,
})

const secretsRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/secrets',
  component: SecretsPage,
})

const registriesRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/registries',
  component: RegistriesPage,
})

const catalogRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/catalog',
  component: CatalogPage,
})

const loadBalancersRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/load-balancers',
  component: () => (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Load Balancers</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">Manage load balancer services</p>
      </div>
      <div className="bg-kontrol-surface border border-kontrol-border rounded-xl p-16 text-center">
        <p className="text-kontrol-text-dim">Load balancer management coming soon</p>
      </div>
    </div>
  ),
})

const logsRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/logs',
  component: () => (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Logs</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">Aggregated log viewer</p>
      </div>
      <div className="bg-kontrol-surface border border-kontrol-border rounded-xl p-16 text-center">
        <p className="text-kontrol-text-dim">Log aggregation coming soon</p>
      </div>
    </div>
  ),
})

const alertsRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/alerts',
  component: () => (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Alerts</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">Alert rules and notifications</p>
      </div>
      <div className="bg-kontrol-surface border border-kontrol-border rounded-xl p-16 text-center">
        <p className="text-kontrol-text-dim">Alert management coming soon</p>
      </div>
    </div>
  ),
})

const settingsRoute = createRoute({
  getParentRoute: () => authenticatedRoute,
  path: '/settings',
  component: SettingsPage,
})

const routeTree = rootRoute.addChildren([
  loginRoute,
  authenticatedRoute.addChildren([
    dashboardRoute,
    stacksRoute,
    stackDetailRoute,
    servicesRoute,
    containersRoute,
    hostsRoute,
    volumesRoute,
    networksRoute,
    secretsRoute,
    registriesRoute,
    catalogRoute,
    loadBalancersRoute,
    logsRoute,
    alertsRoute,
    settingsRoute,
  ]),
])

export const router = createRouter({
  routeTree,
  defaultPreload: 'intent',
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
