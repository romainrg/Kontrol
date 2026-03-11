import { forwardRef, type InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
  icon?: React.ReactNode
}

export const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, icon, className, ...props }, ref) => {
    return (
      <div className="w-full">
        {label && (
          <label className="block text-sm font-medium text-kontrol-text-muted mb-1.5">
            {label}
          </label>
        )}
        <div className="relative">
          {icon && (
            <div className="absolute left-3 top-1/2 -translate-y-1/2 text-kontrol-text-dim">
              {icon}
            </div>
          )}
          <input
            ref={ref}
            className={cn(
              'w-full bg-kontrol-bg border border-kontrol-border rounded-lg px-3 py-2 text-sm text-kontrol-text placeholder:text-kontrol-text-dim focus:outline-none focus:ring-2 focus:ring-kontrol-accent/50 focus:border-kontrol-accent transition-colors',
              icon && 'pl-10',
              error && 'border-red-500 focus:ring-red-500/50',
              className,
            )}
            {...props}
          />
        </div>
        {error && <p className="mt-1 text-xs text-red-400">{error}</p>}
      </div>
    )
  },
)

Input.displayName = 'Input'

interface SelectProps extends React.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string
  error?: string
  options: { value: string; label: string }[]
}

export function Select({ label, error, options, className, ...props }: SelectProps) {
  return (
    <div className="w-full">
      {label && (
        <label className="block text-sm font-medium text-kontrol-text-muted mb-1.5">
          {label}
        </label>
      )}
      <select
        className={cn(
          'w-full bg-kontrol-bg border border-kontrol-border rounded-lg px-3 py-2 text-sm text-kontrol-text focus:outline-none focus:ring-2 focus:ring-kontrol-accent/50 focus:border-kontrol-accent transition-colors appearance-none',
          error && 'border-red-500 focus:ring-red-500/50',
          className,
        )}
        {...props}
      >
        {options.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
      </select>
      {error && <p className="mt-1 text-xs text-red-400">{error}</p>}
    </div>
  )
}
