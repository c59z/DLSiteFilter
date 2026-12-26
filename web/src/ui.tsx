import { useEffect, useRef, useState, type ReactNode } from 'react'
import { ArrowRight, Check, ChevronDown, Search, X } from 'lucide-react'
import { format, rjID, toggle, type Entry } from './model'

export const Modal = ({
  title,
  close,
  children,
  wide = false,
}: {
  title: string
  close: () => void
  children: ReactNode
  wide?: boolean
}) => {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const node = ref.current!
    node.showModal()
    node.querySelector<HTMLElement>('[data-focus]')?.focus()
    return () => node.close()
  }, [])
  return (
    <dialog
      className={wide ? 'wide' : ''}
      aria-label={title}
      ref={ref}
      onCancel={(e) => {
        e.preventDefault()
        close()
      }}
      onClick={(e) => {
        if (e.target === ref.current) close()
      }}
    >
      <div className="sheet">
        <div className="sheet-head">
          <h2>{title}</h2>
          <button aria-label="关闭" className="icon" onClick={close}>
            <X />
          </button>
        </div>
        {children}
      </div>
    </dialog>
  )
}

export const SearchBox = ({
  submit,
  initial = '',
}: {
  submit: (term: string) => void
  initial?: string
}) => {
  const [value, setValue] = useState(initial)
  const ref = useRef<HTMLInputElement>(null)
  useEffect(() => {
    // 保留输入中的原始数字和光标位置，方便继续输入八位编号。
    setValue((current) => (initial && rjID(current) === initial ? current : initial))
  }, [initial])
  useEffect(() => {
    const id = rjID(value)
    if (!id || id === initial) return
    const timer = setTimeout(() => submit(id), 350)
    return () => clearTimeout(timer)
  }, [value, initial, submit])
  useEffect(() => {
    const shortcut = (e: KeyboardEvent) => {
      if (
        e.key === '/' &&
        !document.querySelector('dialog[open]') &&
        !(e.target as HTMLElement).matches('input,textarea,[role="combobox"][aria-expanded="true"]')
      ) {
        e.preventDefault()
        ref.current?.focus()
      }
    }
    window.addEventListener('keydown', shortcut)
    return () => window.removeEventListener('keydown', shortcut)
  }, [])
  return (
    <form
      className="searchbox"
      onSubmit={(e) => {
        e.preventDefault()
        submit(value.trim())
      }}
    >
      <Search size={17} />
      <input
        ref={ref}
        value={value}
        maxLength={256}
        aria-label="搜索作品"
        onChange={(e) => {
          const next = e.target.value
          setValue(next)
          if (!next && initial) submit('')
        }}
        placeholder="输入作品名、RJ 编号或社团名称"
      />
      {value ? (
        <button
          type="button"
          className="icon"
          aria-label="清空搜索"
          onClick={() => {
            setValue('')
            if (initial) submit('')
            ref.current?.focus()
          }}
        >
          <X size={16} />
        </button>
      ) : (
        <kbd>/</kbd>
      )}
      <button className="primary submit" aria-label="搜索">
        <ArrowRight size={17} />
      </button>
    </form>
  )
}

export const Section = ({
  title,
  children,
  open = true,
  badge,
}: {
  title: string
  children: ReactNode
  open?: boolean
  badge?: number
}) => {
  return (
    <details open={open}>
      <summary>
        {title}
        {!!badge && <small>{badge}</small>}
        <ChevronDown size={15} />
      </summary>
      <div className="section-body">{children}</div>
    </details>
  )
}

export const Picker = ({
  title,
  items,
  selected,
  live = false,
  max,
  save,
  close,
}: {
  title: string
  items: Record<string, Entry>
  selected: string[]
  live?: boolean
  max: number
  save: (list: string[]) => void
  close: () => void
}) => {
  const [draft, setDraft] = useState(selected)
  const ids = live ? selected : draft
  const setIds = live ? save : setDraft
  const [term, setTerm] = useState('')
  const [group, setGroup] = useState('')
  const all = Object.entries(items)
  const categories = [...new Set(all.map(([, item]) => item.category))]
  const matches = all
    .filter(
      ([id, item]) =>
        (!group || item.category === group) &&
        (id + ' ' + item.name).toLowerCase().includes(term.trim().toLowerCase()),
    )
    .sort((a, b) => (b[1].count ?? 0) - (a[1].count ?? 0))
  return (
    <Modal title={title} close={close} wide>
      <label className="field-search">
        <Search />
        <input
          data-focus
          placeholder="搜索名称或编号"
          value={term}
          onChange={(e) => setTerm(e.target.value)}
        />
      </label>
      <div className="pills categories">
        {['', ...categories].map((name) => (
          <button key={name} className={name === group ? 'selected' : ''} onClick={() => setGroup(name)}>
            {name || '全部'}
          </button>
        ))}
      </div>
      <div className="picked pills">
        {ids.length === 0 && <span className="muted">尚未选择</span>}
        {ids.map((id) => (
          <button className="selected" key={id} onClick={() => setIds(toggle(ids, id))}>
            {items[id]?.name || id}
            <X size={13} />
          </button>
        ))}
      </div>
      <div className="picker-list">
        {matches.map(([id, item]) => {
          const on = ids.includes(id)
          return (
            <button
              key={id}
              aria-pressed={on}
              className={on ? 'selected' : ''}
              disabled={!on && ids.length >= max}
              onClick={() => setIds(toggle(ids, id))}
            >
              {item.name}
              {on ? <Check size={15} /> : item.count != null && <small>{format(item.count)}</small>}
            </button>
          )
        })}
        {!matches.length && <p className="muted">没有匹配项</p>}
      </div>
      <div className="actions">
        <button className="link" onClick={() => setIds([])}>
          清空
        </button>
        <span className="muted">
          已选 {ids.length} / {max}
        </span>
        <button
          className="primary"
          onClick={() => {
            if (!live) save(ids)
            close()
          }}
        >
          {live ? '完成' : '确定'}
        </button>
      </div>
    </Modal>
  )
}
