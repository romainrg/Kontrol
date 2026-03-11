import { cn } from '@/lib/utils'

interface TableProps {
  children: React.ReactNode
  className?: string
}

export function Table({ children, className }: TableProps) {
  return (
    <div className={cn('overflow-x-auto', className)}>
      <table className="w-full text-sm">{children}</table>
    </div>
  )
}

export function TableHeader({ children, className }: TableProps) {
  return (
    <thead className={cn('border-b border-kontrol-border', className)}>
      {children}
    </thead>
  )
}

export function TableBody({ children, className }: TableProps) {
  return <tbody className={cn('divide-y divide-kontrol-border/50', className)}>{children}</tbody>
}

interface TableRowProps {
  children: React.ReactNode
  className?: string
  onClick?: () => void
}

export function TableRow({ children, className, onClick }: TableRowProps) {
  return (
    <tr
      className={cn(
        'hover:bg-kontrol-surface/50 transition-colors',
        onClick && 'cursor-pointer',
        className,
      )}
      onClick={onClick}
    >
      {children}
    </tr>
  )
}

interface TableCellProps {
  children: React.ReactNode
  className?: string
  header?: boolean
}

export function TableHead({ children, className }: TableCellProps) {
  return (
    <th
      className={cn(
        'px-4 py-3 text-left text-xs font-medium text-kontrol-text-dim uppercase tracking-wider',
        className,
      )}
    >
      {children}
    </th>
  )
}

export function TableCell({ children, className }: TableCellProps) {
  return (
    <td className={cn('px-4 py-3 text-kontrol-text-muted', className)}>
      {children}
    </td>
  )
}

interface EmptyStateProps {
  icon?: React.ReactNode
  title: string
  description?: string
  action?: React.ReactNode
}

export function EmptyState({ icon, title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      {icon && <div className="text-kontrol-text-dim mb-4">{icon}</div>}
      <h3 className="text-sm font-medium text-kontrol-text mb-1">{title}</h3>
      {description && (
        <p className="text-sm text-kontrol-text-dim mb-4">{description}</p>
      )}
      {action}
    </div>
  )
}
