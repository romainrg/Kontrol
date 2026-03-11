import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Server, Plus, Trash2, Power, PowerOff, Copy, Check } from 'lucide-react'
import { hosts as hostsApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardBody } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Modal } from '@/components/ui/Modal'
import { Input } from '@/components/ui/Input'
import { ProgressBar } from '@/components/ui/ProgressBar'
import { EmptyState } from '@/components/ui/Table'
import { formatRelative } from '@/lib/utils'

export function HostsPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [regCmd, setRegCmd] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  const { data: hostList, isLoading } = useQuery({
    queryKey: ['hosts', currentEnvironmentId],
    queryFn: () => hostsApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      hostsApi.create({ environment_id: currentEnvironmentId!, name }),
    onSuccess: (data: any) => {
      queryClient.invalidateQueries({ queryKey: ['hosts'] })
      setRegCmd(data.registration_cmd)
      setName('')
    },
  })

  const activateMutation = useMutation({
    mutationFn: (id: string) => hostsApi.activate(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['hosts'] }),
  })

  const deactivateMutation = useMutation({
    mutationFn: (id: string) => hostsApi.deactivate(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['hosts'] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => hostsApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['hosts'] }),
  })

  function copyRegistrationCommand() {
    if (!regCmd) return
    navigator.clipboard.writeText(regCmd)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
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
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Hosts</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">
            Manage registered hosts and their resources
          </p>
        </div>
        <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
          Add Host
        </Button>
      </div>

      {hostList && hostList.length > 0 ? (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
          {hostList.map((host) => (
            <Card key={host.id}>
              <CardBody>
                <div className="flex items-start justify-between mb-4">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-lg bg-purple-500/10 flex items-center justify-center">
                      <Server size={18} className="text-purple-400" />
                    </div>
                    <div>
                      <h3 className="font-semibold text-sm">{host.name}</h3>
                      <p className="text-xs font-mono text-kontrol-text-dim">{host.ip || 'No IP'}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <StateBadge state={host.agent_state} />
                  </div>
                </div>

                <div className="space-y-3 mb-4">
                  <ProgressBar
                    label="CPU"
                    value={Math.round(host.cpu_used)}
                    max={host.cpu_total || 100}
                    unit="%"
                  />
                  <ProgressBar
                    label="Memory"
                    value={host.mem_used_mb}
                    max={host.mem_total_mb || 1}
                    unit=" MB"
                  />
                  <ProgressBar
                    label="Disk"
                    value={host.disk_used_gb}
                    max={host.disk_total_gb || 1}
                    unit=" GB"
                  />
                </div>

                <div className="flex flex-wrap gap-1.5 mb-4">
                  {host.labels && typeof host.labels === 'object' &&
                    Object.entries(host.labels).map(([key, val]) => (
                      <span
                        key={key}
                        className="px-2 py-0.5 rounded text-[10px] bg-kontrol-bg border border-kontrol-border font-mono"
                      >
                        {key}={val}
                      </span>
                    ))}
                </div>

                <div className="flex items-center justify-between pt-3 border-t border-kontrol-border/50">
                  <div className="text-[10px] text-kontrol-text-dim space-x-3">
                    {host.docker_version && <span>Docker {host.docker_version}</span>}
                    {host.os && <span>{host.os}</span>}
                    {host.last_seen_at && <span>Seen {formatRelative(host.last_seen_at)}</span>}
                  </div>
                  <div className="flex items-center gap-1">
                    {host.agent_state === 'inactive' ? (
                      <button
                        onClick={() => activateMutation.mutate(host.id)}
                        className="p-1.5 rounded hover:bg-kontrol-hover text-emerald-400 transition-colors"
                        title="Activate"
                      >
                        <Power size={14} />
                      </button>
                    ) : (
                      <button
                        onClick={() => deactivateMutation.mutate(host.id)}
                        className="p-1.5 rounded hover:bg-kontrol-hover text-yellow-400 transition-colors"
                        title="Deactivate"
                      >
                        <PowerOff size={14} />
                      </button>
                    )}
                    <button
                      onClick={() => {
                        if (confirm('Delete this host?')) deleteMutation.mutate(host.id)
                      }}
                      className="p-1.5 rounded hover:bg-kontrol-hover text-red-400 transition-colors"
                      title="Delete"
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                </div>
              </CardBody>
            </Card>
          ))}
        </div>
      ) : (
        <Card>
          <EmptyState
            icon={<Server size={40} />}
            title="No hosts registered"
            description="Add a host and register it using the agent command"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Add Host
              </Button>
            }
          />
        </Card>
      )}

      <Modal
        open={createOpen}
        onClose={() => {
          setCreateOpen(false)
          setRegCmd(null)
        }}
        title={regCmd ? 'Registration Command' : 'Add Host'}
      >
        {regCmd ? (
          <div className="space-y-4">
            <p className="text-sm text-kontrol-text-muted">
              Run this command on the host to register the agent:
            </p>
            <div className="relative">
              <pre className="bg-kontrol-bg border border-kontrol-border rounded-lg p-4 text-xs font-mono text-kontrol-text overflow-x-auto whitespace-pre-wrap break-all">
                {regCmd}
              </pre>
              <button
                onClick={copyRegistrationCommand}
                className="absolute top-3 right-3 p-1.5 rounded hover:bg-kontrol-hover text-kontrol-text-dim transition-colors"
              >
                {copied ? <Check size={14} className="text-emerald-400" /> : <Copy size={14} />}
              </button>
            </div>
            <div className="flex justify-end">
              <Button
                variant="secondary"
                onClick={() => {
                  setCreateOpen(false)
                  setRegCmd(null)
                }}
              >
                Done
              </Button>
            </div>
          </div>
        ) : (
          <form
            onSubmit={(e) => {
              e.preventDefault()
              createMutation.mutate()
            }}
            className="space-y-4"
          >
            <Input
              label="Host Name"
              placeholder="worker-01"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
              autoFocus
            />
            <div className="flex justify-end gap-3 pt-2">
              <Button variant="secondary" onClick={() => setCreateOpen(false)} type="button">
                Cancel
              </Button>
              <Button type="submit" loading={createMutation.isPending}>
                Create
              </Button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  )
}
