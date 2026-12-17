import type { ReactNode } from 'react'

interface EmptyStateProps {
  icon?: ReactNode
  title: string
  description: string
  action?: ReactNode
}

export function EmptyState({ icon, title, description, action }: EmptyStateProps) {
  return (
    <div className="py-12 px-4 text-center max-w-md mx-auto animate-fade-in">
      {icon && (
        <div className="mx-auto mb-3 h-10 w-10 rounded-full bg-pill text-ink-2 inline-flex items-center justify-center">
          {icon}
        </div>
      )}
      <h3 className="text-sm font-semibold text-ink">{title}</h3>
      <p className="text-[13px] text-ink-2 mt-1 leading-relaxed">{description}</p>
      {action && <div className="mt-4 flex items-center justify-center gap-2">{action}</div>}
    </div>
  )
}
