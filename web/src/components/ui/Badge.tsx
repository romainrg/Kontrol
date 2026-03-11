import { cn } from '@/lib/utils'

type BadgeVariant = 'default' | 'success' | 'warning' | 'danger' | 'info' | 'muted'

const variantStyles: Record<BadgeVariant, string> = {
  default: 'bg-kontrol-border/50 text-kontrol-text-muted',
  success: 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30',
  warning: 'bg-yellow-500/15 text-yellow-400 border-yellow-500/30',
  danger: 'bg-red-500/15 text-red-400 border-red-500/30',
  info: 'bg-blue-500/15 text-blue-400 border-blue-500/30',
  muted: 'bg-kontrol-border/30 text-kontrol-text-dim',
}

const stateVariantMap: Record<string, BadgeVariant> = {
  active: 'success',
  running: 'success',
  healthy: 'success',
  inactive: 'muted',
  stopped: 'muted',
  disconnected: 'danger',
  error: 'danger',
  unhealthy: 'danger',
  upgrading: 'warning',
  upgraded: 'info',
  starting: 'info',
  stopping: 'warning',
  restarting: 'warning',
  reconnecting: 'warning',
  initializing: 'info',
  unknown: 'muted',
  removed: 'muted',
}

interface BadgeProps {
  children: React.ReactNode
  variant?: BadgeVariant
  className?: string
  dot?: boolean
}

export function Badge({ children, variant = 'default', className, dot = false }: BadgeProps) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium border border-transparent',
        variantStyles[variant],
        className,
      )}
    >
      {dot && (
        <span
          className={cn('w-1.5 h-1.5 rounded-full', {
            'bg-current': true,
          })}
        />
      )}
      {children}
    </span>
  )
}

interface StateBadgeProps {
  state: string
  className?: string
}

export function StateBadge({ state, className }: StateBadgeProps) {
  const variant = stateVariantMap[state] || 'default'
  return (
    <Badge variant={variant} dot className={className}>
      {state}
    </Badge>
  )
}
