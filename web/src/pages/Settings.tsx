import { useQuery } from '@tanstack/react-query'
import { Settings as SettingsIcon, Globe, Users, Key } from 'lucide-react'
import { environments as envApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { useAuthStore } from '@/store/auth'
import { Card, CardHeader, CardBody } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'

export function SettingsPage() {
  const { currentEnvironmentId } = useEnvironmentStore()
  const { user } = useAuthStore()

  const { data: currentEnv } = useQuery({
    queryKey: ['environment', currentEnvironmentId],
    queryFn: () => envApi.get(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Settings</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">Platform and environment configuration</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Globe size={16} className="text-kontrol-text-dim" />
              Current Environment
            </div>
          </CardHeader>
          <CardBody>
            {currentEnv ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">Name</span>
                  <span className="text-sm font-medium">{currentEnv.name}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">State</span>
                  <StateBadge state={currentEnv.state} />
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">Orchestration</span>
                  <span className="text-sm font-mono">{currentEnv.orchestration || 'kontrol'}</span>
                </div>
                {currentEnv.description && (
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-kontrol-text-muted">Description</span>
                    <span className="text-sm">{currentEnv.description}</span>
                  </div>
                )}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">ID</span>
                  <span className="text-xs font-mono text-kontrol-text-dim">{currentEnv.id}</span>
                </div>
              </div>
            ) : (
              <p className="text-sm text-kontrol-text-dim">No environment selected</p>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Users size={16} className="text-kontrol-text-dim" />
              User Profile
            </div>
          </CardHeader>
          <CardBody>
            {user ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">Login</span>
                  <span className="text-sm font-medium">{user.login}</span>
                </div>
                {user.display_name && (
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-kontrol-text-muted">Display Name</span>
                    <span className="text-sm">{user.display_name}</span>
                  </div>
                )}
                {user.email && (
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-kontrol-text-muted">Email</span>
                    <span className="text-sm">{user.email}</span>
                  </div>
                )}
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">Admin</span>
                  <span className="text-sm">{user.is_admin ? 'Yes' : 'No'}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-sm text-kontrol-text-muted">Auth Provider</span>
                  <span className="text-sm font-mono">{user.auth_provider}</span>
                </div>
              </div>
            ) : (
              <p className="text-sm text-kontrol-text-dim">Not logged in</p>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Key size={16} className="text-kontrol-text-dim" />
              API Keys
            </div>
          </CardHeader>
          <CardBody>
            <p className="text-sm text-kontrol-text-dim text-center py-8">
              API key management will be available here
            </p>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <SettingsIcon size={16} className="text-kontrol-text-dim" />
              Platform
            </div>
          </CardHeader>
          <CardBody>
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <span className="text-sm text-kontrol-text-muted">Version</span>
                <span className="text-sm font-mono">0.1.0</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm text-kontrol-text-muted">Engine</span>
                <span className="text-sm font-mono">Kontrol</span>
              </div>
            </div>
          </CardBody>
        </Card>
      </div>
    </div>
  )
}
