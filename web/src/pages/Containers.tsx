import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Container as ContainerIcon, RotateCcw, Square, Trash2, Filter } from 'lucide-react'
import { containers as containersApi, hosts as hostsApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardHeader } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
  EmptyState,
} from '@/components/ui/Table'
import { formatRelative, truncateId } from '@/lib/utils'
import type { ContainerState } from '@/api/types'

export function ContainersPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [stateFilter, setStateFilter] = useState<ContainerState | 'all'>('all')
  const [hostFilter, setHostFilter] = useState<string>('all')

  const { data: containerList, isLoading } = useQuery({
    queryKey: ['containers', currentEnvironmentId],
    queryFn: () => containersApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const { data: hostList } = useQuery({
    queryKey: ['hosts', currentEnvironmentId],
    queryFn: () => hostsApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const stopMutation = useMutation({
    mutationFn: (id: string) => containersApi.stop(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  })

  const restartMutation = useMutation({
    mutationFn: (id: string) => containersApi.restart(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => containersApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['containers'] }),
  })

  const states: (ContainerState | 'all')[] = [
    'all',
    'running',
    'stopped',
    'starting',
    'stopping',
    'error',
    'restarting',
  ]

  const filtered = containerList?.filter((c) => {
    if (stateFilter !== 'all' && c.state !== stateFilter) return false
    if (hostFilter !== 'all' && c.host_id !== hostFilter) return false
    return true
  })

  function getHostName(hostId: string): string {
    const host = hostList?.find((h) => h.id === hostId)
    return host?.name ?? truncateId(hostId)
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="animate-spin h-8 w-8 border-2 border-kontrol-accent border-t-transparent rounded-full" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Containers</h1>
        <p className="text-sm text-kontrol-text-dim mt-1">
          All containers in this environment
        </p>
      </div>

      <div className="flex items-center gap-3">
        <div className="flex items-center gap-2 text-sm text-kontrol-text-dim">
          <Filter size={14} />
          <span>Filter:</span>
        </div>
        <div className="flex gap-1">
          {states.map((state) => (
            <button
              key={state}
              onClick={() => setStateFilter(state)}
              className={`px-3 py-1 rounded-lg text-xs font-medium transition-colors ${
                stateFilter === state
                  ? 'bg-kontrol-accent/15 text-kontrol-accent'
                  : 'text-kontrol-text-dim hover:text-kontrol-text hover:bg-kontrol-surface'
              }`}
            >
              {state === 'all' ? 'All' : state}
            </button>
          ))}
        </div>
        {hostList && hostList.length > 0 && (
          <select
            value={hostFilter}
            onChange={(e) => setHostFilter(e.target.value)}
            className="bg-kontrol-bg border border-kontrol-border rounded-lg px-3 py-1 text-xs text-kontrol-text-muted"
          >
            <option value="all">All Hosts</option>
            {hostList.map((h) => (
              <option key={h.id} value={h.id}>
                {h.name}
              </option>
            ))}
          </select>
        )}
      </div>

      <Card>
        <CardHeader>
          Containers ({filtered?.length ?? 0})
        </CardHeader>
        {filtered && filtered.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Image</TableHead>
                <TableHead>State</TableHead>
                <TableHead>Health</TableHead>
                <TableHead>Host</TableHead>
                <TableHead>IP</TableHead>
                <TableHead>Restarts</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filtered.map((ctr) => (
                <TableRow key={ctr.id}>
                  <TableCell>
                    <span className="font-medium text-kontrol-text">{ctr.name}</span>
                    {ctr.docker_id && (
                      <p className="text-[10px] font-mono text-kontrol-text-dim">
                        {truncateId(ctr.docker_id)}
                      </p>
                    )}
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
                    <span className="text-xs">{getHostName(ctr.host_id)}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{ctr.overlay_ip || '-'}</span>
                  </TableCell>
                  <TableCell>
                    <span className={ctr.restart_count > 0 ? 'text-yellow-400' : ''}>
                      {ctr.restart_count}
                    </span>
                  </TableCell>
                  <TableCell>{formatRelative(ctr.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-1">
                      {ctr.state === 'running' && (
                        <>
                          <button
                            onClick={() => restartMutation.mutate(ctr.id)}
                            className="p-1.5 rounded hover:bg-kontrol-hover text-kontrol-text-dim transition-colors"
                            title="Restart"
                          >
                            <RotateCcw size={14} />
                          </button>
                          <button
                            onClick={() => stopMutation.mutate(ctr.id)}
                            className="p-1.5 rounded hover:bg-kontrol-hover text-yellow-400 transition-colors"
                            title="Stop"
                          >
                            <Square size={14} />
                          </button>
                        </>
                      )}
                      <button
                        onClick={() => {
                          if (confirm('Delete this container?'))
                            deleteMutation.mutate(ctr.id)
                        }}
                        className="p-1.5 rounded hover:bg-kontrol-hover text-red-400 transition-colors"
                        title="Delete"
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : (
          <EmptyState
            icon={<ContainerIcon size={40} />}
            title="No containers"
            description={
              stateFilter !== 'all'
                ? `No containers with state "${stateFilter}"`
                : 'No containers in this environment'
            }
          />
        )}
      </Card>
    </div>
  )
}
