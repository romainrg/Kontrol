import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { HardDrive, Plus, Trash2 } from 'lucide-react'
import { volumes as volumesApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardHeader } from '@/components/ui/Card'
import { Button } from '@/components/ui/Button'
import { Modal } from '@/components/ui/Modal'
import { Input } from '@/components/ui/Input'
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

export function VolumesPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [driver, setDriver] = useState('local')

  const { data: volumeList, isLoading } = useQuery({
    queryKey: ['volumes', currentEnvironmentId],
    queryFn: () => volumesApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      volumesApi.create({
        environment_id: currentEnvironmentId!,
        name,
        driver,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['volumes'] })
      setCreateOpen(false)
      setName('')
      setDriver('local')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => volumesApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['volumes'] }),
  })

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
          <h1 className="text-2xl font-bold">Volumes</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Manage persistent storage volumes</p>
        </div>
        <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
          Add Volume
        </Button>
      </div>

      <Card>
        <CardHeader>Volumes ({volumeList?.length ?? 0})</CardHeader>
        {volumeList && volumeList.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Driver</TableHead>
                <TableHead>ID</TableHead>
                <TableHead>Labels</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {volumeList.map((vol) => (
                <TableRow key={vol.id}>
                  <TableCell>
                    <span className="font-medium text-kontrol-text">{vol.name}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{vol.driver}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs text-kontrol-text-dim">
                      {truncateId(vol.id)}
                    </span>
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-wrap gap-1">
                      {vol.labels && Object.entries(vol.labels).map(([k, v]) => (
                        <span
                          key={k}
                          className="px-1.5 py-0.5 rounded text-[10px] bg-kontrol-bg border border-kontrol-border font-mono"
                        >
                          {k}={v}
                        </span>
                      ))}
                      {(!vol.labels || Object.keys(vol.labels).length === 0) && (
                        <span className="text-kontrol-text-dim">-</span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell>{formatRelative(vol.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <button
                      onClick={() => {
                        if (confirm('Delete this volume?')) deleteMutation.mutate(vol.id)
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
            icon={<HardDrive size={40} />}
            title="No volumes"
            description="Create a volume for persistent storage"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Create Volume
              </Button>
            }
          />
        )}
      </Card>

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Create Volume">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            createMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Name"
            placeholder="my-volume"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoFocus
          />
          <Input
            label="Driver"
            placeholder="local"
            value={driver}
            onChange={(e) => setDriver(e.target.value)}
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
      </Modal>
    </div>
  )
}
