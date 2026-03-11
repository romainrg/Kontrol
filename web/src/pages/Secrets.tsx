import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Plus, Trash2, Eye, EyeOff } from 'lucide-react'
import { secrets as secretsApi } from '@/api/client'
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

export function SecretsPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [value, setValue] = useState('')
  const [type, setType] = useState('env')
  const [showValues, setShowValues] = useState(false)

  const { data: secretList, isLoading } = useQuery({
    queryKey: ['secrets', currentEnvironmentId],
    queryFn: () => secretsApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      secretsApi.create({
        environment_id: currentEnvironmentId!,
        name,
        value,
        type,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['secrets'] })
      setCreateOpen(false)
      setName('')
      setValue('')
      setType('env')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => secretsApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['secrets'] }),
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
          <h1 className="text-2xl font-bold">Secrets</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Manage encrypted secrets and credentials</p>
        </div>
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            icon={showValues ? <EyeOff size={14} /> : <Eye size={14} />}
            onClick={() => setShowValues(!showValues)}
          >
            {showValues ? 'Hide' : 'Show'}
          </Button>
          <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
            Add Secret
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader>Secrets ({secretList?.length ?? 0})</CardHeader>
        {secretList && secretList.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Type</TableHead>
                <TableHead>Value</TableHead>
                <TableHead>ID</TableHead>
                <TableHead>Rotated</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {secretList.map((secret) => (
                <TableRow key={secret.id}>
                  <TableCell>
                    <span className="font-medium text-kontrol-text">{secret.name}</span>
                  </TableCell>
                  <TableCell>
                    <Badge variant={secret.type === 'env' ? 'info' : 'muted'}>
                      {secret.type}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs">
                      {showValues ? '(encrypted)' : '••••••••'}
                    </span>
                  </TableCell>
                  <TableCell>
                    <span className="font-mono text-xs text-kontrol-text-dim">
                      {truncateId(secret.id)}
                    </span>
                  </TableCell>
                  <TableCell>
                    {secret.rotated_at
                      ? formatRelative(secret.rotated_at)
                      : <span className="text-kontrol-text-dim">Never</span>
                    }
                  </TableCell>
                  <TableCell>{formatRelative(secret.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <button
                      onClick={() => {
                        if (confirm('Delete this secret?')) deleteMutation.mutate(secret.id)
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
            icon={<KeyRound size={40} />}
            title="No secrets"
            description="Add secrets to use in your services"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Add Secret
              </Button>
            }
          />
        )}
      </Card>

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Create Secret">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            createMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Name"
            placeholder="DB_PASSWORD"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoFocus
          />
          <Input
            label="Value"
            type="password"
            placeholder="Enter secret value"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            required
          />
          <div>
            <label className="block text-sm font-medium text-kontrol-text-muted mb-1.5">
              Type
            </label>
            <div className="flex gap-3">
              {['env', 'file'].map((t) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setType(t)}
                  className={`px-4 py-2 rounded-lg text-sm border transition-colors ${
                    type === t
                      ? 'border-kontrol-accent bg-kontrol-accent/10 text-kontrol-accent'
                      : 'border-kontrol-border text-kontrol-text-muted hover:bg-kontrol-hover'
                  }`}
                >
                  {t === 'env' ? 'Environment Variable' : 'File'}
                </button>
              ))}
            </div>
          </div>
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
