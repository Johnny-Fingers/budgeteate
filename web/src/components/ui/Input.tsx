import type { InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from 'react'
import { cn } from '../../lib/cn'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  pill?: boolean
}

export function Input({ pill = false, className, ...rest }: InputProps) {
  return (
    <input
      className={cn(
        'h-[38px] w-full text-sm text-ink placeholder:text-ink-3',
        'transition-colors duration-150 focus:outline-none focus:ring-2 focus:ring-accent/25 focus:border-accent',
        'disabled:opacity-60 disabled:bg-subtle',
        pill
          ? 'bg-pill border border-transparent rounded-full px-4 focus:bg-canvas'
          : 'bg-canvas border border-hairline rounded-lg px-3',
        className,
      )}
      {...rest}
    />
  )
}

export function Select({ className, children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      className={cn(
        'h-[38px] w-full bg-canvas border border-hairline rounded-lg px-3 text-sm text-ink',
        'transition-colors duration-150 focus:outline-none focus:ring-2 focus:ring-accent/25 focus:border-accent',
        'disabled:opacity-60 disabled:bg-subtle cursor-pointer',
        className,
      )}
      {...rest}
    >
      {children}
    </select>
  )
}

export function Field({
  label,
  hint,
  error,
  children,
  className,
}: {
  label: string
  hint?: string
  error?: string
  children: ReactNode
  className?: string
}) {
  return (
    <label className={cn('block space-y-1.5', className)}>
      <span className="block text-[13px] font-medium text-ink">{label}</span>
      {children}
      {error ? (
        <span className="block text-xs text-negative">{error}</span>
      ) : hint ? (
        <span className="block text-xs text-ink-2">{hint}</span>
      ) : null}
    </label>
  )
}
