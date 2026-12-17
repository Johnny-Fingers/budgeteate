import {
  Car,
  CreditCard,
  GraduationCap,
  HeartPulse,
  Home,
  PiggyBank,
  Shirt,
  ShoppingBag,
  Sparkles,
  Utensils,
  Zap,
} from 'lucide-react'
import { cn } from '../../lib/cn'

const PALETTE = [
  { bg: '#EBF2FF', fg: '#2962FF' },
  { bg: '#E6F5F2', fg: '#089981' },
  { bg: '#F3EEFF', fg: '#7C3AED' },
  { bg: '#FEF6E6', fg: '#D97706' },
  { bg: '#FEEBED', fg: '#E11D48' },
  { bg: '#EEF2FF', fg: '#4F46E5' },
  { bg: '#ECFEFF', fg: '#0891B2' },
  { bg: '#F1F5F9', fg: '#475569' },
]

function pickIcon(name: string) {
  const n = name
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
  if (/vivienda|casa|hogar|alquiler|depto/.test(n)) return Home
  if (/aliment|comida|super|mercado|gastr/.test(n)) return Utensils
  if (/transporte|auto|movilidad|nafta|viaje/.test(n)) return Car
  if (/salud|medic|farmacia|obra social/.test(n)) return HeartPulse
  if (/educa|estudio|curso|facultad/.test(n)) return GraduationCap
  if (/ropa|indument|vestimenta/.test(n)) return Shirt
  if (/servicio|luz|agua|gas|internet/.test(n)) return Zap
  if (/ahorro|invers|fondo/.test(n)) return PiggyBank
  if (/ocio|salida|entreten|tiempo libre/.test(n)) return Sparkles
  if (/compra|consumo|varios|personal/.test(n)) return ShoppingBag
  if (/impuesto|banco|finanza|tarjeta/.test(n)) return CreditCard
  return null
}

interface AreaIconProps {
  areaId: number
  name: string
  size?: 'sm' | 'md'
  className?: string
}

export function AreaIcon({ areaId, name, size = 'md', className }: AreaIconProps) {
  const tone = PALETTE[Math.abs(areaId) % PALETTE.length]
  const Icon = pickIcon(name)
  const dim = size === 'sm' ? 'h-7 w-7 text-[11px]' : 'h-8 w-8 text-xs'
  const iconSz = size === 'sm' ? 14 : 15

  return (
    <span
      aria-hidden="true"
      style={{ backgroundColor: tone.bg, color: tone.fg }}
      className={cn('inline-flex shrink-0 items-center justify-center rounded-full font-semibold', dim, className)}
    >
      {Icon ? <Icon size={iconSz} strokeWidth={1.8} /> : name.trim().charAt(0).toUpperCase() || '?'}
    </span>
  )
}
