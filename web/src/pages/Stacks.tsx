import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Layers, Plus, Play, Square, Trash2, Box } from 'lucide-react'
import { stacks as stacksApi, services as servicesApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardBody } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Modal } from '@/components/ui/Modal'
import { Input } from '@/components/ui/Input'
import { EmptyState } from '@/components/ui/Table'
import { formatRelative } from '@/lib/utils'

export function StacksPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')

  const { data: stackList, isLoading } = useQuery({
    queryKey: ['stacks', currentEnvironmentId],
    queryFn: () => stacksApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const { data: serviceList } = useQuery({
    queryKey: ['services', currentEnvironmentId],
    queryFn: () => servicesApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const createMutation = useMutation({
    mutationFn: () =>
      stacksApi.create({
        environment_id: currentEnvironmentId!,
        name,
        description,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['stacks'] })
      setCreateOpen(false)
      setName('')
      setDescription('')
    },
  })

  const startMutation = useMutation({
    mutationFn: (id: string) => stacksApi.start(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['stacks'] }),
  })

  const stopMutation = useMutation({
    mutationFn: (id: string) => stacksApi.stop(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['stacks'] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => stacksApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['stacks'] }),
  })

  function getServiceCount(stackId: string): number {
    return serviceList?.filter((s) => s.stack_id === stackId).length ?? 0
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
          <h1 className="text-2xl font-bold">Stacks</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">
            Manage application stacks and their services
          </p>
        </div>
        <Button icon={<Plus size={16} />} onClick={() => setCreateOpen(true)}>
          Add Stack
        </Button>
      </div>

      {stackList && stackList.length > 0 ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {stackList.map((stack) => (
            <Card
              key={stack.id}
              hover
              onClick={() => navigate({ to: '/stacks/$stackId', params: { stackId: stack.id } })}
            >
              <CardBody>
                <div className="flex items-start justify-between mb-3">
                  <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-lg bg-kontrol-accent/10 flex items-center justify-center">
                      <Layers size={18} className="text-kontrol-accent" />
                    </div>
                    <div>
                      <h3 className="font-semibold text-sm">{stack.name}</h3>
                      {stack.description && (
                        <p className="text-xs text-kontrol-text-dim mt-0.5 line-clamp-1">
                          {stack.description}
                        </p>
                      )}
                    </div>
                  </div>
                  <StateBadge state={stack.state} />
                </div>

                <div className="flex items-center justify-between pt-3 border-t border-kontrol-border/50">
                  <div className="flex items-center gap-1.5 text-xs text-kontrol-text-dim">
                    <Box size={12} />
                    <span>{getServiceCount(stack.id)} services</span>
                  </div>

                  <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                    {stack.state === 'inactive' && (
                      <button
                        onClick={() => startMutation.mutate(stack.id)}
                        className="p-1.5 rounded-md hover:bg-kontrol-hover text-emerald-400 transition-colors"
                        title="Start"
                      >
                        <Play size={14} />
                      </button>
                    )}
                    {stack.state === 'active' && (
                      <button
                        onClick={() => stopMutation.mutate(stack.id)}
                        className="p-1.5 rounded-md hover:bg-kontrol-hover text-yellow-400 transition-colors"
                        title="Stop"
                      >
                        <Square size={14} />
                      </button>
                    )}
                    <button
                      onClick={() => {
                        if (confirm('Delete this stack?')) deleteMutation.mutate(stack.id)
                      }}
                      className="p-1.5 rounded-md hover:bg-kontrol-hover text-red-400 transition-colors"
                      title="Delete"
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                </div>

                <p className="text-[10px] text-kontrol-text-dim mt-2">
                  Updated {formatRelative(stack.updated_at)}
                </p>
              </CardBody>
            </Card>
          ))}
        </div>
      ) : (
        <Card>
          <EmptyState
            icon={<Layers size={40} />}
            title="No stacks yet"
            description="Create a stack to group related services together"
            action={
              <Button size="sm" onClick={() => setCreateOpen(true)}>
                Create Stack
              </Button>
            }
          />
        </Card>
      )}

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Create Stack">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            createMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Name"
            placeholder="my-app"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
            autoFocus
          />
          <Input
            label="Description"
            placeholder="Optional description"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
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
