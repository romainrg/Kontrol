import { useState, type FormEvent } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { ShieldCheck } from 'lucide-react'
import { useAuthStore } from '@/store/auth'
import { Button } from '@/components/ui/Button'
import { Input } from '@/components/ui/Input'

export function LoginPage() {
  const navigate = useNavigate()
  const { login, isLoading, error, clearError } = useAuthStore()
  const [loginValue, setLoginValue] = useState('')
  const [password, setPassword] = useState('')

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    try {
      await login(loginValue, password)
      navigate({ to: '/' })
    } catch {
      // error is set in store
    }
  }

  return (
    <div className="min-h-screen bg-kontrol-bg flex items-center justify-center px-4">
      <div className="w-full max-w-sm">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-kontrol-accent/10 mb-4">
            <ShieldCheck size={32} className="text-kontrol-accent" />
          </div>
          <h1 className="text-2xl font-bold tracking-tight">Kontrol</h1>
          <p className="text-sm text-kontrol-text-dim mt-1">Docker Orchestration Platform</p>
        </div>

        <form
          onSubmit={handleSubmit}
          className="bg-kontrol-surface border border-kontrol-border rounded-xl p-6 space-y-4"
        >
          <h2 className="text-lg font-semibold text-center mb-2">Sign in</h2>

          {error && (
            <div className="bg-red-500/10 border border-red-500/30 rounded-lg px-4 py-3 text-sm text-red-400">
              {error}
            </div>
          )}

          <Input
            label="Login"
            type="text"
            placeholder="admin"
            value={loginValue}
            onChange={(e) => {
              setLoginValue(e.target.value)
              clearError()
            }}
            autoFocus
            required
          />

          <Input
            label="Password"
            type="password"
            placeholder="Enter your password"
            value={password}
            onChange={(e) => {
              setPassword(e.target.value)
              clearError()
            }}
            required
          />

          <Button type="submit" className="w-full" loading={isLoading}>
            Sign in
          </Button>
        </form>

        <p className="text-center text-xs text-kontrol-text-dim mt-6">
          Kontrol v0.1.0
        </p>
      </div>
    </div>
  )
}
