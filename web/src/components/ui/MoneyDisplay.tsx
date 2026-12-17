import { cn } from '../../lib/cn'
import { formatAmount } from '../../lib/format'

export type MoneyTone = 'neutral' | 'positive' | 'negative' | 'muted' | 'auto'

interface MoneyDisplayProps {
  cents: number
  currency?: string
  tone?: MoneyTone
  decimals?: boolean
  sign?: boolean
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  showCurrency?: boolean
  className?: string
}

const SIZE_MAP = {
  xs: { val: 'text-xs font-medium', cur: 'text-[10px]' },
  sm: { val: 'text-[13px] font-medium', cur: 'text-[10px]' },
  md: { val: 'text-sm font-semibold', cur: 'text-[11px]' },
  lg: { val: 'text-[20px] font-bold tracking-tight', cur: 'text-[11px]' },
  xl: { val: 'text-[22px] sm:text-[24px] font-bold tracking-tight', cur: 'text-[11px]' },
}

export function MoneyDisplay({
  cents,
  currency = 'ARS',
  tone = 'neutral',
  decimals = true,
  sign = false,
  size = 'md',
  showCurrency = true,
  className,
}: MoneyDisplayProps) {
  const resolvedTone =
    tone === 'auto'
      ? cents > 0
        ? 'positive'
        : cents < 0
          ? 'negative'
          : 'neutral'
      : tone

  const toneClass =
    resolvedTone === 'positive'
      ? 'text-positive'
      : resolvedTone === 'negative'
        ? 'text-negative'
        : resolvedTone === 'muted'
          ? 'text-ink-2'
          : 'text-ink'

  const sz = SIZE_MAP[size]

  return (
    <span className={cn('inline-flex items-baseline gap-1 tabular whitespace-nowrap', toneClass, className)}>
      <span className={sz.val}>{formatAmount(cents, { decimals, sign })}</span>
      {showCurrency && (
        <span className={cn('font-medium uppercase text-ink-2 tracking-wide', sz.cur)}>{currency}</span>
      )}
    </span>
  )
}
