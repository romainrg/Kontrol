import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Box, Plus, Minus, RotateCcw, ArrowUpCircle, Trash2 } from 'lucide-react'
import { services as servicesApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardHeader } from '@/components/ui/Card'
import { StateBadge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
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

export function ServicesPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()

  const { data: serviceList, isLoading } = useQuery({
    queryKey: ['services', currentEnvironmentId],
    queryFn: () => servicesApi.list(currentEnvironmentId!),
    enabled: !!currentEnvironmentId,
  })

  const scaleMutation = useMutation({
    mutationFn: ({ id, scale }: { id: string; scale: number }) =>
      servicesApi.scale(id, scale),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['services'] }),
  })

  const rollbackMutation = useMutation({
    mutationFn: (id: string) => servicesApi.rollback(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['services'] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => servicesApi.delete(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['services'] }),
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
          <h1 className="text-2xl font-bold">Services</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">
            All services across stacks in this environment
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          Services ({serviceList?.length ?? 0})
        </CardHeader>
        {serviceList && serviceList.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Stack</TableHead>
                <TableHead>Image</TableHead>
                <TableHead>State</TableHead>
                <TableHead>Scale</TableHead>
                <TableHead>Ports</TableHead>
                <TableHead>Updated</TableHead>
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
                    <span className="font-mono text-xs">{truncateId(svc.stack_id)}</span>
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
                            id: svc.id,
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
                            id: svc.id,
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
                  <TableCell>{formatRelative(svc.updated_at)}</TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-1">
                      {svc.state === 'upgrading' && (
                        <button
                          onClick={() => rollbackMutation.mutate(svc.id)}
                          className="p-1.5 rounded hover:bg-kontrol-hover text-yellow-400 transition-colors"
                          title="Rollback"
                        >
                          <RotateCcw size={14} />
                        </button>
                      )}
                      {svc.upgrade_state === 'upgraded' && (
                        <Button
                          size="sm"
                          variant="ghost"
                          icon={<ArrowUpCircle size={14} />}
                          onClick={() => servicesApi.finishUpgrade(svc.id).then(() =>
                            queryClient.invalidateQueries({ queryKey: ['services'] })
                          )}
                        >
                          Finish
                        </Button>
                      )}
                      <button
                        onClick={() => {
                          if (confirm('Delete this service?'))
                            deleteMutation.mutate(svc.id)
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
            icon={<Box size={40} />}
            title="No services"
            description="Services will appear here when you create stacks"
          />
        )}
      </Card>
    </div>
  )
}
