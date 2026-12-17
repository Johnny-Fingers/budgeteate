import type { CSSProperties } from 'react'

/** Staggered entrance delay for list rows; capped so long lists never feel slow. */
export function stagger(index: number, step = 30, max = 12): CSSProperties {
  return { ['--delay' as string]: `${Math.min(index, max) * step}ms` } as CSSProperties
}

export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
}
