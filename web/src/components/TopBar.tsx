import { useState, useRef, useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ChevronDown, LogOut, User, Globe } from 'lucide-react'
import { environments as envApi } from '@/api/client'
import { useAuthStore } from '@/store/auth'
import { useEnvironmentStore } from '@/store/environment'
import { useWebSocketStore } from '@/store/websocket'

export function TopBar() {
  const { user, logout } = useAuthStore()
  const { currentEnvironmentId, setCurrentEnvironmentId } = useEnvironmentStore()
  const { connect, disconnect, isConnected } = useWebSocketStore()

  const [envDropdownOpen, setEnvDropdownOpen] = useState(false)
  const [userDropdownOpen, setUserDropdownOpen] = useState(false)
  const envRef = useRef<HTMLDivElement>(null)
  const userRef = useRef<HTMLDivElement>(null)

  const { data: envList } = useQuery({
    queryKey: ['environments'],
    queryFn: envApi.list,
  })

  const currentEnv = envList?.find((e) => e.id === currentEnvironmentId)

  useEffect(() => {
    if (envList && envList.length > 0 && !currentEnvironmentId) {
      setCurrentEnvironmentId(envList[0].id)
    }
  }, [envList, currentEnvironmentId, setCurrentEnvironmentId])

  useEffect(() => {
    if (currentEnvironmentId) {
      connect(currentEnvironmentId)
    }
    return () => {
      disconnect()
    }
  }, [currentEnvironmentId, connect, disconnect])

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (envRef.current && !envRef.current.contains(e.target as Node)) {
        setEnvDropdownOpen(false)
      }
      if (userRef.current && !userRef.current.contains(e.target as Node)) {
        setUserDropdownOpen(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  return (
    <header className="h-14 bg-kontrol-surface border-b border-kontrol-border flex items-center justify-between px-6 fixed top-0 left-60 right-0 z-30">
      <div className="flex items-center gap-4">
        <div ref={envRef} className="relative">
          <button
            onClick={() => setEnvDropdownOpen(!envDropdownOpen)}
            className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-kontrol-bg border border-kontrol-border hover:border-kontrol-hover text-sm transition-colors"
          >
            <Globe size={14} className="text-kontrol-accent" />
            <span className="text-kontrol-text">
              {currentEnv?.name || 'Select Environment'}
            </span>
            <ChevronDown size={14} className="text-kontrol-text-dim" />
          </button>

          {envDropdownOpen && envList && (
            <div className="absolute top-full left-0 mt-1 w-64 bg-kontrol-surface border border-kontrol-border rounded-lg shadow-xl py-1 z-50">
              {envList.map((env) => (
                <button
                  key={env.id}
                  onClick={() => {
                    setCurrentEnvironmentId(env.id)
                    setEnvDropdownOpen(false)
                  }}
                  className="w-full flex items-center justify-between px-4 py-2 text-sm hover:bg-kontrol-hover transition-colors"
                >
                  <span className={env.id === currentEnvironmentId ? 'text-kontrol-accent font-medium' : 'text-kontrol-text-muted'}>
                    {env.name}
                  </span>
                  <span className="text-[10px] text-kontrol-text-dim uppercase">{env.state}</span>
                </button>
              ))}
            </div>
          )}
        </div>

        {isConnected && (
          <div className="flex items-center gap-1.5 text-xs text-kontrol-text-dim">
            <div className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
            Live
          </div>
        )}
      </div>

      <div className="flex items-center gap-3">
        <div ref={userRef} className="relative">
          <button
            onClick={() => setUserDropdownOpen(!userDropdownOpen)}
            className="flex items-center gap-2 px-3 py-1.5 rounded-lg hover:bg-kontrol-hover text-sm transition-colors"
          >
            <div className="w-7 h-7 rounded-full bg-kontrol-accent/20 flex items-center justify-center">
              <User size={14} className="text-kontrol-accent" />
            </div>
            <span className="text-kontrol-text-muted">
              {user?.display_name || user?.login || 'User'}
            </span>
            <ChevronDown size={14} className="text-kontrol-text-dim" />
          </button>

          {userDropdownOpen && (
            <div className="absolute top-full right-0 mt-1 w-48 bg-kontrol-surface border border-kontrol-border rounded-lg shadow-xl py-1 z-50">
              <div className="px-4 py-2 border-b border-kontrol-border">
                <p className="text-sm font-medium">{user?.display_name || user?.login}</p>
                <p className="text-xs text-kontrol-text-dim">{user?.email}</p>
              </div>
              <button
                onClick={() => {
                  logout()
                  setUserDropdownOpen(false)
                }}
                className="w-full flex items-center gap-2 px-4 py-2 text-sm text-red-400 hover:bg-kontrol-hover transition-colors"
              >
                <LogOut size={14} />
                Sign out
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  )
}
