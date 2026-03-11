import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { BookMarked, Plus, Trash2, Star } from 'lucide-react'
import { registries as registriesApi } from '@/api/client'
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

export function RegistriesPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [serverAddress, setServerAddress] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')

  const { data: registryList, isLoading } = useQuery({
    queryKey: ['registries', currentEnvironmentId],
    queryFn: () => registriesApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      registriesApi.create({
        environment_id: currentEnvironmentId!,
        name,
        server_address: serverAddress,
        username: username || undefined,
        password: password || undefined,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['registries'] })
      setCreateOpen(false)
      setName('')
      setServerAddress('')
      setUsername('')
      setPassword('')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => registriesApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['registries'] }),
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
          <h1 className="text-2xl font-bold">Registries</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Manage Docker image registries</p>
        </div>
        <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
          Add Registry
        </Button>
      </div>

      <Card>
        <CardHeader>Registries ({registryList?.length ?? 0})</CardHeader>
        {registryList && registryList.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Server</TableHead>
                <TableHead>Username</TableHead>
                <TableHead>Default</TableHead>
                <TableHead>ID</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {registryList.map((reg) => (
                <TableRow key={reg.id}>
                  <TableCell>
                    <span className="font-medium text-kontrol-text">{reg.name}</span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">{reg.server_address}</span>
                  </TableCell>
                  <TableCell>
                    <span className="text-xs">{reg.username || '-'}</span>
                  </TableCell>
                  <TableCell>
                    {reg.is_default ? (
                      <Badge variant="success">
                        <Star size={10} className="mr-1" />
                        Default
                      </Badge>
                    ) : (
                      <span className="text-kontrol-text-dim">-</span>
                    )}
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs text-kontrol-text-dim">
                      {truncateId(reg.id)}
                    </span>
                  </TableCell>
                  <TableCell>{formatRelative(reg.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <button
                      onClick={() => {
                        if (confirm('Delete this registry?')) deleteMutation.mutate(reg.id)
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
            icon={<BookMarked size={40} />}
            title="No registries"
            description="Add a Docker registry to pull private images"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Add Registry
              </Button>
            }
          />
        )}
      </Card>

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Add Registry">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            createMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Name"
            placeholder="Docker Hub"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoFocus
          />
          <Input
            label="Server Address"
            placeholder="https://index.docker.io/v1/"
            value={serverAddress}
            onChange={(e) => setServerAddress(e.target.value)}
            required
          />
          <Input
            label="Username (optional)"
            placeholder="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
          <Input
            label="Password (optional)"
            type="password"
            placeholder="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          <div className="flex justify-end gap-3 pt-2">
            <Button variant="secondary" onClick={() => setCreateOpen(false)} type="button">
              Cancel
            </Button>
            <Button type="submit" loading={createMutation.isPending}>
              Add
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
