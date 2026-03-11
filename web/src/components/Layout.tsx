import { useState } from 'react'
import { Outlet } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Globe, Plus } from 'lucide-react'
import { Sidebar } from './Sidebar'
import { TopBar } from './TopBar'
import { Button } from './ui/Button'
import { Input } from './ui/Input'
import { environments as envApi } from '@/api/client'
import { useEnvironmentStore } from '@/store/environment'

function OnboardingScreen() {
  const queryClient = useQueryClient()
  const { setCurrentEnvironmentId } = useEnvironmentStore()
  const [name, setName] = useState('Default')
  const [description, setDescription] = useState('')

  const createMutation = useMutation({
    mutationFn: () => envApi.create({ name, description }),
    onSuccess: (env) => {
      setCurrentEnvironmentId(env.id)
      queryClient.invalidateQueries({ queryKey: ['environments'] })
    },
  })

  return (
    <div className="min-h-screen bg-kontrol-bg flex items-center justify-center">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <div className="w-16 h-16 rounded-2xl bg-kontrol-accent/20 flex items-center justify-center mx-auto mb-4">
            <Globe size={32} className="text-kontrol-accent" />
          </div>
          <h1 className="text-2xl font-bold text-kontrol-text">Welcome to Kontrol</h1>
          <p className="text-kontrol-text-muted mt-2">
            Create your first environment to start orchestrating containers.
          </p>
        </div>

        <div className="bg-kontrol-surface border border-kontrol-border rounded-xl p-6">
          <h2 className="text-lg font-semibold text-kontrol-text mb-4 flex items-center gap-2">
            <Plus size={18} className="text-kontrol-accent" />
            Create Environment
          </h2>

          <form
            onSubmit={(e) => {
              e.preventDefault()
              if (name.trim()) createMutation.mutate()
            }}
            className="space-y-4"
          >
            <Input
              label="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Production, Staging, Dev"
              required
            />
            <Input
              label="Description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Optional description"
            />

            {createMutation.isError && (
              <p className="text-sm text-red-400">
                {(createMutation.error as Error)?.message || 'Failed to create environment'}
              </p>
            )}

            <Button
              type="submit"
              className="w-full"
              loading={createMutation.isPending}
            >
              Create Environment
            </Button>
          </form>
        </div>
      </div>
    </div>
  )
}

export function Layout() {
  const { currentEnvironmentId } = useEnvironmentStore()

  const { data: envList, isLoading } = useQuery({
    queryKey: ['environments'],
    queryFn: envApi.list,
  })

  if (isLoading) {
    return (
      <div className="min-h-screen bg-kontrol-bg flex items-center justify-center">
        <div className="text-kontrol-text-muted">Loading...</div>
      </div>
    )
  }

  const hasEnvironments = envList && envList.length > 0
  const hasSelection = hasEnvironments && currentEnvironmentId

  if (!hasEnvironments) {
    return <OnboardingScreen />
  }

  return (
    <div className="min-h-screen bg-kontrol-bg">
      <Sidebar />
      <TopBar />
      <main className="ml-60 pt-14">
        <div className="p-6">
          {hasSelection ? (
            <Outlet />
          ) : (
            <div className="text-center py-20 text-kontrol-text-muted">
              Select an environment from the top bar to continue.
            </div>
          )}
        </div>
      </main>
    </div>
  )
}
