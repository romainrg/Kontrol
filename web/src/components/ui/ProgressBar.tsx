import { cn } from '@/lib/utils'

interface ProgressBarProps {
  value: number
  max: number
  label?: string
  unit?: string
  className?: string
  size?: 'sm' | 'md'
}

function getColor(percentage: number): string {
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 70) return 'bg-yellow-500'
  return 'bg-kontrol-accent'
}

export function ProgressBar({
  value,
  max,
  label,
  unit = '',
  className,
  size = 'md',
}: ProgressBarProps) {
  const percentage = max > 0 ? Math.min((value / max) * 100, 100) : 0
  const barColor = getColor(percentage)

  return (
    <div className={cn('w-full', className)}>
      {label && (
        <div className="flex items-center justify-between mb-1.5">
          <span className="text-xs font-medium text-kontrol-text-muted">{label}</span>
          <span className="text-xs text-kontrol-text-dim">
            {value}
            {unit} / {max}
            {unit}
          </span>
        </div>
      )}
      <div
        className={cn(
          'w-full bg-kontrol-border/50 rounded-full overflow-hidden',
          size === 'sm' ? 'h-1.5' : 'h-2',
        )}
      >
        <div
          className={cn('h-full rounded-full transition-all duration-500', barColor)}
          style={{ width: `${percentage}%` }}
        />
      </div>
    </div>
  )
}
