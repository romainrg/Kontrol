import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Network as NetworkIcon, Plus, Trash2 } from 'lucide-react'
import { networks as networksApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardHeader } from '@/components/ui/Card'
import { Badge } from '@/components/ui/Badge'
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

export function NetworksPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [driver, setDriver] = useState('bridge')
  const [subnet, setSubnet] = useState('')

  const { data: networkList, isLoading } = useQuery({
    queryKey: ['networks', currentEnvironmentId],
    queryFn: () => networksApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      networksApi.create({
        environment_id: currentEnvironmentId!,
        name,
        driver,
        subnet: subnet || undefined,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['networks'] })
      setCreateOpen(false)
      setName('')
      setDriver('bridge')
      setSubnet('')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => networksApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['networks'] }),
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
          <h1 className="text-2xl font-bold">Networks</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Manage container networks</p>
        </div>
        <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
          Add Network
        </Button>
      </div>

      <Card>
        <CardHeader>Networks ({networkList?.length ?? 0})</CardHeader>
        {networkList && networkList.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Driver</TableHead>
                <TableHead>Subnet</TableHead>
                <TableHead>Gateway</TableHead>
                <TableHead>Internal</TableHead>
                <TableHead>ID</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {networkList.map((net) => (
                <TableRow key={net.id}>
                  <TableCell>
                    <span className="font-medium text-kontrol-text">{net.name}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{net.driver}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{net.subnet || '-'}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{net.gateway || '-'}</span>
                  </TableCell>
                  <TableCell>
                    {net.internal ? (
                      <Badge variant="warning">Internal</Badge>
                    ) : (
                      <span className="text-kontrol-text-dim">-</span>
                    )}
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs text-kontrol-text-dim">
                      {truncateId(net.id)}
                    </span>
                  </TableCell>
                  <TableCell>{formatRelative(net.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <button
                      onClick={() => {
                        if (confirm('Delete this network?')) deleteMutation.mutate(net.id)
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
            icon={<NetworkIcon size={40} />}
            title="No networks"
            description="Create a network for container communication"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Create Network
              </Button>
            }
          />
        )}
      </Card>

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Create Network">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            createMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Name"
            placeholder="my-network"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoFocus
          />
          <Input
            label="Driver"
            placeholder="bridge"
            value={driver}
            onChange={(e) => setDriver(e.target.value)}
          />
          <Input
            label="Subnet (optional)"
            placeholder="10.0.0.0/24"
            value={subnet}
            onChange={(e) => setSubnet(e.target.value)}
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
