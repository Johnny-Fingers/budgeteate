import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react'
import { createPortal } from 'react-dom'
import { Check, ChevronDown } from 'lucide-react'
import { cn } from '../../lib/cn'

export interface DropdownOption {
  value: string
  label: string
  disabled?: boolean
}

export interface DropdownGroup {
  label: string
  options: DropdownOption[]
}

interface DropdownProps {
  value: string
  onChange: (value: string) => void
  options?: DropdownOption[]
  groups?: DropdownGroup[]
  placeholder?: string
  disabled?: boolean
  'aria-label'?: string
  className?: string
}

interface MenuPosition {
  top?: number
  bottom?: number
  left: number
  width: number
  maxHeight: number
}

export function Dropdown({
  value,
  onChange,
  options,
  groups,
  placeholder = 'Seleccionar…',
  disabled = false,
  'aria-label': ariaLabel,
  className,
}: DropdownProps) {
  const [open, setOpen] = useState(false)
  const [activeIdx, setActiveIdx] = useState(-1)
  const [pos, setPos] = useState<MenuPosition | null>(null)

  const triggerRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)

  const flatOptions = useMemo(() => {
    const out: DropdownOption[] = []
    if (options) out.push(...options)
    if (groups) {
      for (const g of groups) out.push(...g.options)
    }
    return out
  }, [options, groups])

  const selectedOption = useMemo(
    () => flatOptions.find((o) => o.value === value),
    [flatOptions, value],
  )

  const computePosition = useCallback(() => {
    const btn = triggerRef.current
    if (!btn) return
    const rect = btn.getBoundingClientRect()
    const gap = 6
    const margin = 8
    const spaceBelow = window.innerHeight - rect.bottom - margin - gap
    const spaceAbove = rect.top - margin - gap
    const openUp = spaceBelow < 180 && spaceAbove > spaceBelow

    const width = Math.min(Math.max(rect.width, 180), window.innerWidth - margin * 2)
    const left = Math.min(Math.max(margin, rect.left), window.innerWidth - width - margin)

    if (openUp) {
      setPos({
        bottom: window.innerHeight - rect.top + gap,
        left,
        width,
        maxHeight: Math.min(264, Math.max(120, spaceAbove)),
      })
    } else {
      setPos({
        top: rect.bottom + gap,
        left,
        width,
        maxHeight: Math.min(264, Math.max(120, spaceBelow)),
      })
    }
  }, [])

  useLayoutEffect(() => {
    if (!open) return
    computePosition()
  }, [open, computePosition])

  useEffect(() => {
    if (!open) return
    const selectedIdx = flatOptions.findIndex((o) => o.value === value && !o.disabled)
    setActiveIdx(selectedIdx >= 0 ? selectedIdx : flatOptions.findIndex((o) => !o.disabled))

    const onPointerDown = (e: MouseEvent) => {
      const target = e.target as Node
      if (triggerRef.current?.contains(target) || menuRef.current?.contains(target)) return
      setOpen(false)
    }
    const onKeyDown = (e: globalThis.KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        e.stopPropagation()
        setOpen(false)
        triggerRef.current?.focus()
      }
    }
    const onViewportChange = (e: Event) => {
      if (e.type === 'scroll' && menuRef.current?.contains(e.target as Node)) return
      computePosition()
    }

    document.addEventListener('mousedown', onPointerDown)
    window.addEventListener('keydown', onKeyDown, true)
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      window.removeEventListener('keydown', onKeyDown, true)
      window.removeEventListener('resize', onViewportChange)
      window.removeEventListener('scroll', onViewportChange, true)
    }
  }, [open, flatOptions, value, computePosition])

  useEffect(() => {
    if (!open || activeIdx < 0) return
    const el = menuRef.current?.querySelector<HTMLElement>(`[data-opt-idx="${activeIdx}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  }, [open, activeIdx])

  function selectValue(next: string) {
    onChange(next)
    setOpen(false)
    triggerRef.current?.focus()
  }

  function moveActive(step: 1 | -1) {
    if (flatOptions.length === 0) return
    let idx = activeIdx
    for (let i = 0; i < flatOptions.length; i++) {
      idx = (idx + step + flatOptions.length) % flatOptions.length
      if (!flatOptions[idx].disabled) {
        setActiveIdx(idx)
        return
      }
    }
  }

  function onTriggerKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    if (disabled) return
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      if (!open) setOpen(true)
      else moveActive(1)
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      if (!open) setOpen(true)
      else moveActive(-1)
    } else if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      if (!open) {
        setOpen(true)
      } else if (activeIdx >= 0 && flatOptions[activeIdx] && !flatOptions[activeIdx].disabled) {
        selectValue(flatOptions[activeIdx].value)
      }
    } else if (e.key === 'Home' && open) {
      e.preventDefault()
      const first = flatOptions.findIndex((o) => !o.disabled)
      if (first >= 0) setActiveIdx(first)
    } else if (e.key === 'End' && open) {
      e.preventDefault()
      for (let i = flatOptions.length - 1; i >= 0; i--) {
        if (!flatOptions[i].disabled) {
          setActiveIdx(i)
          break
        }
      }
    }
  }

  let runningIdx = 0
  const renderOption = (opt: DropdownOption) => {
    const idx = runningIdx++
    const isSelected = opt.value === value
    const isActive = idx === activeIdx
    return (
      <button
        key={`${idx}-${opt.value}`}
        type="button"
        role="option"
        aria-selected={isSelected}
        disabled={opt.disabled}
        data-opt-idx={idx}
        onMouseEnter={() => !opt.disabled && setActiveIdx(idx)}
        onClick={() => !opt.disabled && selectValue(opt.value)}
        className={cn(
          'w-full px-3 py-1.5 text-left text-[13px] flex items-center justify-between gap-2 transition-colors cursor-pointer',
          'disabled:opacity-45 disabled:cursor-not-allowed',
          isSelected
            ? 'text-accent font-medium bg-accent/[0.06]'
            : isActive
              ? 'bg-pill text-ink'
              : 'text-ink hover:bg-pill',
        )}
      >
        <span className="truncate">{opt.label}</span>
        {isSelected && <Check size={14} strokeWidth={2.3} className="shrink-0 text-accent" />}
      </button>
    )
  }

  return (
    <>
      <button
        ref={triggerRef}
        type="button"
        role="combobox"
        aria-expanded={open}
        aria-haspopup="listbox"
        aria-label={ariaLabel}
        disabled={disabled}
        onClick={() => !disabled && setOpen((v) => !v)}
        onKeyDown={onTriggerKeyDown}
        className={cn(
          'h-[38px] w-full bg-canvas border rounded-lg px-3 text-sm text-left',
          'inline-flex items-center justify-between gap-2 transition-colors duration-150 cursor-pointer',
          'focus:outline-none focus:ring-2 focus:ring-accent/25 focus:border-accent',
          'disabled:opacity-60 disabled:bg-subtle disabled:cursor-not-allowed',
          open ? 'border-accent ring-2 ring-accent/25' : 'border-hairline hover:border-ink-3/70',
          className,
        )}
      >
        <span className={cn('truncate', selectedOption ? 'text-ink' : 'text-ink-3')}>
          {selectedOption ? selectedOption.label : placeholder}
        </span>
        <ChevronDown
          size={15}
          className={cn('shrink-0 text-ink-3 transition-transform duration-150', open && 'rotate-180 text-accent')}
        />
      </button>

      {open &&
        pos &&
        createPortal(
          <div
            ref={menuRef}
            role="listbox"
            aria-label={ariaLabel}
            onClick={(e) => e.stopPropagation()}
            style={{
              position: 'fixed',
              top: pos.top,
              bottom: pos.bottom,
              left: pos.left,
              width: pos.width,
              maxHeight: pos.maxHeight,
            }}
            className="z-[60] bg-canvas border border-hairline rounded-xl shadow-float py-1.5 overflow-y-auto animate-fade-in"
          >
            {options && options.map(renderOption)}
            {groups &&
              groups.map((group, gIdx) => (
                <div
                  key={group.label}
                  className={cn(gIdx > 0 || (options && options.length > 0) ? 'mt-1 pt-1 border-t border-line' : '')}
                >
                  <div className="px-3 pt-1.5 pb-1 text-[11px] font-semibold uppercase tracking-wider text-ink-3 select-none">
                    {group.label}
                  </div>
                  {group.options.map(renderOption)}
                </div>
              ))}
            {flatOptions.length === 0 && (
              <p className="px-3 py-2 text-xs text-ink-3">Sin opciones disponibles</p>
            )}
          </div>,
          document.body,
        )}
    </>
  )
}
