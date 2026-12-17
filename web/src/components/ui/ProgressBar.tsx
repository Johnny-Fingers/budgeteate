import { cn } from '../../lib/cn'

interface ProgressBarProps {
  percent: number
  isPaid?: boolean
  hasBudget?: boolean
  height?: 'thin' | 'md'
  className?: string
}

export function ProgressBar({
  percent,
  isPaid = false,
  hasBudget = true,
  height = 'thin',
  className,
}: ProgressBarProps) {
  const clamped = hasBudget ? Math.max(0, Math.min(percent, 100)) : 0
  const fillColor = !hasBudget
    ? 'bg-ink-3/30'
    : isPaid
      ? 'bg-positive'
      : percent > 100
        ? 'bg-negative'
        : percent >= 80
          ? 'bg-warning'
          : 'bg-accent'

  return (
    <div
      className={cn(
        'w-full overflow-hidden rounded-full bg-hairline/75',
        height === 'thin' ? 'h-[4px]' : 'h-[6px]',
        className,
      )}
    >
      <div
        className={cn('h-full rounded-full transition-[width,background-color] duration-500 ease-out', fillColor)}
        style={{ width: `${isPaid && hasBudget ? 100 : clamped}%` }}
      />
    </div>
  )
}
