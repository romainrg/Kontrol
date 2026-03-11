import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { BookMarked, Rocket, Search } from 'lucide-react'
import { catalog as catalogApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'
import { Card, CardBody } from '@/components/ui/Card'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Modal } from '@/components/ui/Modal'
import { Input } from '@/components/ui/Input'
import { EmptyState } from '@/components/ui/Table'

export function CatalogPage() {
  const queryClient = useQueryClient()
  const { currentEnvironmentId } = useEnvironmentStore()
  const [search, setSearch] = useState('')
  const [deployOpen, setDeployOpen] = useState(false)
  const [selectedTemplate, setSelectedTemplate] = useState<string | null>(null)
  const [stackName, setStackName] = useState('')

  const { data: templateList, isLoading } = useQuery({
    queryKey: ['catalog'],
    queryFn: catalogApi.list,
  })

  const deployMutation = useMutation({
    mutationFn: () =>
      catalogApi.deploy(selectedTemplate!, currentEnvironmentId!, stackName),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['stacks'] })
      setDeployOpen(false)
      setStackName('')
      setSelectedTemplate(null)
    },
  })

  const filtered = templateList?.filter(
    (t) =>
      t.name.toLowerCase().includes(search.toLowerCase()) ||
      t.description.toLowerCase().includes(search.toLowerCase()) ||
      t.category.toLowerCase().includes(search.toLowerCase()),
  )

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
          <h1 className="text-2xl font-bold">Catalog</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Deploy applications from templates</p>
        </div>
      </div>

      <div className="max-w-md">
        <Input
          placeholder="Search templates..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          icon={<Search size={16} />}
        />
      </div>

      {filtered && filtered.length > 0 ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {filtered.map((template) => (
            <Card key={template.id} hover>
              <CardBody>
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-12 h-12 rounded-xl bg-kontrol-bg border border-kontrol-border flex items-center justify-center">
                    {template.icon_url ? (
                      <img
                        src={template.icon_url}
                        alt={template.name}
                        className="w-8 h-8 object-contain"
                      />
                    ) : (
                      <BookMarked size={20} className="text-kontrol-text-dim" />
                    )}
                  </div>
                  <div className="flex-1 min-w-0">
                    <h3 className="font-semibold text-sm truncate">{template.name}</h3>
                    <Badge variant="muted">{template.category}</Badge>
                  </div>
                </div>

                <p className="text-xs text-kontrol-text-dim line-clamp-2 mb-4">
                  {template.description}
                </p>

                <div className="flex items-center justify-between">
                  <span className="text-[10px] font-mono text-kontrol-text-dim">
                    v{template.version}
                  </span>
                  <Button
                    size="sm"
                    icon={<Rocket size={12} />}
                    onClick={() => {
                      setSelectedTemplate(template.id)
                      setStackName(template.name.toLowerCase().replace(/\s+/g, '-'))
                      setDeployOpen(true)
                    }}
                  >
                    Deploy
                  </Button>
                </div>
              </CardBody>
            </Card>
          ))}
        </div>
      ) : (
        <Card>
          <EmptyState
            icon={<BookMarked size={40} />}
            title={search ? 'No templates found' : 'No catalog templates'}
            description={
              search
                ? `No templates matching "${search}"`
                : 'Catalog templates will appear here when available'
            }
          />
        </Card>
      )}

      <Modal open={deployOpen} onClose={() => setDeployOpen(false)} title="Deploy Template">
        <form
          onSubmit={(e) => {
            e.preventDefault()
            deployMutation.mutate()
          }}
          className="space-y-4"
        >
          <Input
            label="Stack Name"
            placeholder="my-app"
            value={stackName}
            onChange={(e) => setStackName(e.target.value)}
            required
            autoFocus
          />
          <p className="text-xs text-kontrol-text-dim">
            This will create a new stack from the template in the current environment.
          </p>
          <div className="flex justify-end gap-3 pt-2">
            <Button variant="secondary" onClick={() => setDeployOpen(false)} type="button">
              Cancel
            </Button>
            <Button type="submit" loading={deployMutation.isPending} icon={<Rocket size={14} />}>
              Deploy
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
