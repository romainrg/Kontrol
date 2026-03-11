import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useParams, useNavigate } from '@tanstack/react-router'
import {
  ArrowLeft,
  Box,
  Container,
  ScrollText,
  Activity,
  Plus,
  Minus,
  Trash2,
} from 'lucide-react'
import { stacks as stacksApi, services as servicesApi, containers as containersApi } from '@/api/client'
import { Card, CardHeader, CardBody } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell, EmptyState } from '@/components/ui/Table'
import { formatRelative, truncateId } from '@/lib/utils'

type TabId = 'services' | 'containers' | 'logs' | 'events'

export function StackDetailPage() {
  const { stackId } = useParams({ strict: false }) as { stackId: string }
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [activeTab, setActiveTab] = useState<TabId>('services')

  const { data: stack } = useQuery({
    queryKey: ['stack', stackId],
    queryFn: () => stacksApi.get(stackId),
    enabled: !!stackId,
  })

  const { data: serviceList } = useQuery({
    queryKey: ['services', 'stack', stackId],
    queryFn: () => servicesApi.listByStack(stackId),
    enabled: !!stackId,
  })

  const { data: containerList } = useQuery({
    queryKey: ['containers', 'services', stackId],
    queryFn: async () => {
      if (!serviceList) return []
      const all = await Promise.all(
        serviceList.map((s) => containersApi.listByService(s.id)),
      )
      return all.flat()
    },
    enabled: !!serviceList && serviceList.length > 0,
  })

  const scaleMutation = useMutation({
    mutationFn: ({ serviceId, scale }: { serviceId: string; scale: number }) =>
      servicesApi.scale(serviceId, scale),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['services'] })
    },
  })

  const deleteServiceMutation = useMutation({
    mutationFn: (serviceId: string) => servicesApi.delete(serviceId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['services'] })
    },
  })

  const tabs: { id: TabId; label: string; icon: React.ReactNode }[] = [
    { id: 'services', label: 'Services', icon: <Box size={14} /> },
    { id: 'containers', label: 'Containers', icon: <Container size={14} /> },
    { id: 'logs', label: 'Logs', icon: <ScrollText size={14} /> },
    { id: 'events', label: 'Events', icon: <Activity size={14} /> },
  ]

  if (!stack) {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="animate-spin h-8 w-8 border-2 border-kontrol-accent border-t-transparent rounded-full" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <button
          onClick={() => navigate({ to: '/stacks' })}
          className="p-2 rounded-lg hover:bg-kontrol-surface transition-colors"
        >
          <ArrowLeft size={18} />
        </button>
        <div className="flex-1">
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-bold">{stack.name}</h1>
            <StateBadge state={stack.state} />
          </div>
          {stack.description && (
            <p className="text-sm text-kontrol-text-dim mt-1">{stack.description}</p>
          )}
        </div>
      </div>

      <div className="border-b border-kontrol-border">
        <div className="flex gap-1">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`flex items-center gap-2 px-4 py-2.5 text-sm font-medium border-b-2 transition-colors ${
                activeTab === tab.id
                  ? 'border-kontrol-accent text-kontrol-accent'
                  : 'border-transparent text-kontrol-text-dim hover:text-kontrol-text'
              }`}
            >
              {tab.icon}
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {activeTab === 'services' && (
        <Card>
          <CardHeader>
            Services ({serviceList?.length ?? 0})
          </CardHeader>
          {serviceList && serviceList.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Image</TableHead>
                  <TableHead>State</TableHead>
                  <TableHead>Scale</TableHead>
                  <TableHead>Ports</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {serviceList.map((svc) => (
                  <TableRow key={svc.id}>
                    <TableCell>
                      <span className="font-medium text-kontrol-text">{svc.name}</span>
                    </TableCell>
                    <TableCell>
                      <span className="font-mono text-xs">{svc.image}</span>
                    </TableCell>
                    <TableCell>
                      <StateBadge state={svc.state} />
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <button
                          onClick={() =>
                            scaleMutation.mutate({
                              serviceId: svc.id,
                              scale: Math.max(0, svc.desired_scale - 1),
                            })
                          }
                          className="p-1 rounded hover:bg-kontrol-hover text-kontrol-text-dim transition-colors"
                          disabled={svc.desired_scale <= 0}
                        >
                          <Minus size={14} />
                        </button>
                        <span className="text-sm font-mono min-w-[3ch] text-center">
                          {svc.current_scale}/{svc.desired_scale}
                        </span>
                        <button
                          onClick={() =>
                            scaleMutation.mutate({
                              serviceId: svc.id,
                              scale: svc.desired_scale + 1,
                            })
                          }
                          className="p-1 rounded hover:bg-kontrol-hover text-kontrol-text-dim transition-colors"
                        >
                          <Plus size={14} />
                        </button>
                      </div>
                    </TableCell>
                    <TableCell>
                      {svc.ports?.length > 0 ? (
                        <span className="font-mono text-xs">
                          {svc.ports.map((p) => `${p.host}:${p.container}`).join(', ')}
                        </span>
                      ) : (
                        <span className="text-kontrol-text-dim">-</span>
                      )}
                    </TableCell>
                    <TableCell className="text-right">
                      <button
                        onClick={() => {
                          if (confirm('Delete this service?'))
                            deleteServiceMutation.mutate(svc.id)
                        }}
                        className="p-1.5 rounded hover:bg-kontrol-hover text-red-400 transition-colors"
                      >
                        <Trash2 size={14} />
                      </button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <EmptyState
              icon={<Box size={40} />}
              title="No services"
              description="This stack has no services yet"
            />
          )}
        </Card>
      )}

      {activeTab === 'containers' && (
        <Card>
          <CardHeader>
            Containers ({containerList?.length ?? 0})
          </CardHeader>
          {containerList && containerList.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Image</TableHead>
                  <TableHead>State</TableHead>
                  <TableHead>Health</TableHead>
                  <TableHead>Host</TableHead>
                  <TableHead>Created</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {containerList.map((ctr) => (
                  <TableRow key={ctr.id}>
                    <TableCell>
                      <span className="font-medium text-kontrol-text">{ctr.name}</span>
                    </TableCell>
                    <TableCell>
                      <span className="font-mono text-xs">{ctr.image}</span>
                    </TableCell>
                    <TableCell>
                      <StateBadge state={ctr.state} />
                    </TableCell>
                    <TableCell>
                      <StateBadge state={ctr.health_state} />
                    </TableCell>
                    <TableCell>
                      <span className="font-mono text-xs">{truncateId(ctr.host_id)}</span>
                    </TableCell>
                    <TableCell>{formatRelative(ctr.created_at)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <EmptyState
              icon={<Container size={40} />}
              title="No containers"
              description="No containers running for this stack"
            />
          )}
        </Card>
      )}

      {activeTab === 'logs' && (
        <Card>
          <CardBody>
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <ScrollText size={40} className="text-kontrol-text-dim mb-4" />
              <h3 className="text-sm font-medium mb-1">Log Aggregation</h3>
              <p className="text-sm text-kontrol-text-dim">
                Real-time log streaming will be available here
              </p>
            </div>
          </CardBody>
        </Card>
      )}

      {activeTab === 'events' && (
        <Card>
          <CardBody>
            <div className="flex flex-col items-center justify-center py-16 text-center">
              <Activity size={40} className="text-kontrol-text-dim mb-4" />
              <h3 className="text-sm font-medium mb-1">Stack Events</h3>
              <p className="text-sm text-kontrol-text-dim">
                Events timeline for this stack will be available here
              </p>
            </div>
          </CardBody>
        </Card>
      )}
    </div>
  )
}
