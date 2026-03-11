import { useQuery } from '@tanstack/react-query'
import {
  Layers,
  Container,
  Server,
  AlertTriangle,
  Activity,
} from 'lucide-react'
import { stacks as stacksApi, containers as containersApi, hosts as hostsApi, events as eventsApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardHeader, CardBody } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import { ProgressBar } from '@/components/ui/ProgressBar'
import { formatRelative } from '@/lib/utils'

interface StatCardProps {
  label: string
  value: number | string
  icon: React.ReactNode
  color: string
}

function StatCard({ label, value, icon, color }: StatCardProps) {
  return (
    <Card>
      <CardBody className="flex items-center gap-4">
        <div className={`w-12 h-12 rounded-xl flex items-center justify-center ${color}`}>
          {icon}
        </div>
        <div>
          <p className="text-2xl font-bold">{value}</p>
          <p className="text-xs text-kontrol-text-dim">{label}</p>
        </div>
      </CardBody>
    </Card>
  )
}

export function DashboardPage() {
  const { currentEnvironmentId } = useEnvironmentStore()

  const { data: stackList } = useQuery({
    queryKey: ['stacks', currentEnvironmentId],
    queryFn: () => stacksApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const { data: containerList } = useQuery({
    queryKey: ['containers', currentEnvironmentId],
    queryFn: () => containersApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const { data: hostList } = useQuery({
    queryKey: ['hosts', currentEnvironmentId],
    queryFn: () => hostsApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const { data: eventList } = useQuery({
    queryKey: ['events', currentEnvironmentId],
    queryFn: () => eventsApi.list(currentEnvironmentId!, 1, 20),
    enabled: !!currentEnvironmentId,
  })

  const activeStacks = stackList?.filter((s) => s.state === 'active').length ?? 0
  const runningContainers = containerList?.filter((c) => c.state === 'running').length ?? 0
  const activeHosts = hostList?.filter((h) => h.agent_state === 'active').length ?? 0
  const errorContainers = containerList?.filter((c) => c.state === 'error').length ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Dashboard</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">Environment overview and resource metrics</p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          label="Active Stacks"
          value={activeStacks}
          icon={<Layers size={22} className="text-blue-400" />}
          color="bg-blue-500/10"
        />
        <StatCard
          label="Running Containers"
          value={runningContainers}
          icon={<Container size={22} className="text-emerald-400" />}
          color="bg-emerald-500/10"
        />
        <StatCard
          label="Active Hosts"
          value={activeHosts}
          icon={<Server size={22} className="text-purple-400" />}
          color="bg-purple-500/10"
        />
        <StatCard
          label="Errors"
          value={errorContainers}
          icon={<AlertTriangle size={22} className="text-red-400" />}
          color="bg-red-500/10"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Server size={16} className="text-kontrol-text-dim" />
              Host Resources
            </div>
          </CardHeader>
          <CardBody className="space-y-5">
            {hostList && hostList.length > 0 ? (
              hostList.map((host) => (
                <div key={host.id} className="space-y-3">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-medium">{host.name}</span>
                      <StateBadge state={host.agent_state} />
                    </div>
                    <span className="text-xs text-kontrol-text-dim font-mono">{host.ip}</span>
                  </div>
                  <div className="space-y-2">
                    <ProgressBar
                      label="CPU"
                      value={Math.round(host.cpu_used)}
                      max={host.cpu_total}
                      unit="%"
                      size="sm"
                    />
                    <ProgressBar
                      label="Memory"
                      value={host.mem_used_mb}
                      max={host.mem_total_mb}
                      unit=" MB"
                      size="sm"
                    />
                    <ProgressBar
                      label="Disk"
                      value={host.disk_used_gb}
                      max={host.disk_total_gb}
                      unit=" GB"
                      size="sm"
                    />
                  </div>
                </div>
              ))
            ) : (
              <p className="text-sm text-kontrol-text-dim text-center py-8">
                No hosts registered
              </p>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Activity size={16} className="text-kontrol-text-dim" />
              Recent Activity
            </div>
          </CardHeader>
          <CardBody>
            {eventList && eventList.length > 0 ? (
              <div className="space-y-3">
                {eventList.slice(0, 15).map((event) => (
                  <div
                    key={event.id}
                    className="flex items-start gap-3 py-2 border-b border-kontrol-border/50 last:border-0"
                  >
                    <div className="w-8 h-8 rounded-lg bg-kontrol-bg flex items-center justify-center shrink-0 mt-0.5">
                      <Activity size={14} className="text-kontrol-text-dim" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm">
                        <span className="font-medium text-kontrol-text">{event.action}</span>
                        <span className="text-kontrol-text-dim"> on </span>
                        <span className="text-kontrol-accent">{event.resource_type}</span>
                      </p>
                      {event.message && (
                        <p className="text-xs text-kontrol-text-dim truncate mt-0.5">
                          {event.message}
                        </p>
                      )}
                    </div>
                    <span className="text-[10px] text-kontrol-text-dim shrink-0">
                      {formatRelative(event.created_at)}
                    </span>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-kontrol-text-dim text-center py-8">
                No recent activity
              </p>
            )}
          </CardBody>
        </Card>
      </div>
    </div>
  )
}
