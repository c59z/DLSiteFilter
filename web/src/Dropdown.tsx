import { useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { Check, ChevronDown } from 'lucide-react'
import './dropdown.css'

type Props = {
  label: string
  value: string
  options: readonly (readonly [string, string])[]
  onChange: (value: string) => void
  className?: string
  icon?: ReactNode
}

// Dropdown 保持焦点在触发器上，方向键只移动高亮，确认后才更新选中值。
export const Dropdown = ({ label, value, options, onChange, className = '', icon }: Props) => {
  const id = useId()
  const trigger = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  const [active, setActive] = useState<number | null>(null)
  const open = active !== null
  const selected = options.findIndex(([key]) => key === value)
  const close = () => setActive(null)

  useLayoutEffect(() => {
    const button = trigger.current
    const list = menu.current
    if (!open || !button || !list) return

    const position = () => {
      const anchor = button.getBoundingClientRect()
      const margin = 8
      const gap = 6
      const width = Math.min(anchor.width, document.documentElement.clientWidth - 2 * margin)
      const rightLimit = document.documentElement.clientWidth - width - margin
      const below = window.innerHeight - anchor.bottom - gap - margin
      const above = anchor.top - gap - margin
      const upwards = list.scrollHeight + 2 > below && above > below
      list.style.width = width + 'px'
      list.style.left = Math.max(margin, Math.min(anchor.left, rightLimit)) + 'px'
      list.style.maxHeight = Math.min(320, upwards ? above : below) + 'px'
      list.style.top = (upwards ? anchor.top - gap - list.offsetHeight : anchor.bottom + gap) + 'px'
    }
    const outside = (e: Event) => {
      if (e.target instanceof Node && !button.contains(e.target) && !list.contains(e.target)) close()
    }
    position()
    document.addEventListener('pointerdown', outside, true)
    window.addEventListener('scroll', outside, true)
    window.addEventListener('resize', position)
    return () => {
      document.removeEventListener('pointerdown', outside, true)
      window.removeEventListener('scroll', outside, true)
      window.removeEventListener('resize', position)
    }
  }, [open, options.length])

  useLayoutEffect(() => {
    if (active !== null) menu.current?.children[active]?.scrollIntoView({ block: 'nearest' })
  }, [active])

  const choose = (index: number) => {
    close()
    const option = options[index]
    if (option && option[0] !== value) onChange(option[0])
  }

  const keyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    const last = options.length - 1
    switch (event.key) {
      case 'Tab':
        close()
        return
      case 'Escape':
        if (!open) return
        close()
        break
      case 'ArrowDown':
        setActive(open ? Math.min(last, active + 1) : Math.max(0, selected))
        break
      case 'ArrowUp':
        setActive(open ? Math.max(0, active - 1) : selected < 0 ? last : selected)
        break
      case 'Home':
        setActive(0)
        break
      case 'End':
        setActive(last)
        break
      case 'Enter':
      case ' ':
        if (open) choose(active)
        else setActive(Math.max(0, selected))
        break
      default:
        return
    }
    event.preventDefault()
    event.stopPropagation()
  }

  return (
    <>
      <button
        ref={trigger}
        type="button"
        role="combobox"
        className={'dropdown ' + className}
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        aria-activedescendant={open ? id + '-' + active : undefined}
        disabled={!options.length}
        onClick={() => setActive(open ? null : Math.max(0, selected))}
        onKeyDown={keyDown}
        onBlur={close}
      >
        {icon}
        <span className="dropdown-label">{options[selected]?.[1] ?? label}</span>
        <ChevronDown className="dropdown-chevron" size={15} aria-hidden />
      </button>
      {open &&
        createPortal(
          <div
            ref={menu}
            id={id}
            className="dropdown-menu"
            role="listbox"
            aria-label={label}
            onMouseDown={(e) => e.preventDefault()}
          >
            {options.map(([key, name], index) => (
              <div
                key={key}
                id={id + '-' + index}
                role="option"
                aria-selected={key === value}
                className={index === active ? 'highlighted' : undefined}
                onPointerMove={() => setActive(index)}
                onClick={() => choose(index)}
              >
                <span>{name}</span>
                {key === value && <Check size={15} aria-hidden />}
              </div>
            ))}
          </div>,
          trigger.current?.closest('dialog') ?? document.body,
        )}
    </>
  )
}
