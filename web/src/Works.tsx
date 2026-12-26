import { useEffect, useRef, useState } from 'react'
import {
  AudioLines,
  Ban,
  BookOpen,
  ChevronLeft,
  ChevronRight,
  Ellipsis,
  ExternalLink,
  EyeOff,
  Gamepad2,
  Heart,
  Image,
  Music,
  Sparkles,
  Star,
} from 'lucide-react'
import { ageNames, coverUrl, format, pageSize, price, workUrl, type Labels, type Work } from './model'
import { Modal } from './ui'

export type Actions = {
  labels: Labels
  saved: string[]
  favorite: (w: Work) => void
  similar: (work: Work) => void
  block: (work: Work, field: 'ids' | 'makers') => void
  detail: (work: Work) => void
  hideAdult: boolean
}
export const Cover = ({ work: w, hide }: { work: Work; hide: boolean }) => {
  const [failed, fail] = useState(false)
  const art =
    w.type === 'SOU'
      ? AudioLines
      : w.type === 'MUS'
        ? Music
        : ['MNG', 'SCM', 'DNV', 'NRE', 'WBT'].includes(w.type)
          ? BookOpen
          : ['RPG', 'ADV', 'ACN'].includes(w.type)
            ? Gamepad2
            : Image
  const Icon = hide ? EyeOff : art
  return (
    <div className={'cover tone-' + (Number(w.index.slice(-3)) % 6)}>
      <div className="fallback">
        <Icon size={38} strokeWidth={1.35} />
        <span>{hide ? '已隐藏封面' : w.index}</span>
      </div>
      {!hide && !failed && (
        <img
          loading="lazy"
          alt=""
          src={coverUrl(w.index)}
          referrerPolicy="no-referrer"
          onError={() => fail(true)}
        />
      )}
    </div>
  )
}

export const Rating = ({ w }: { w: Work }) => {
  return (
    <span className="rating">
      <Star size={14} fill="currentColor" />
      {w.rate ? (w.rate / 10).toFixed(1) : '暂无评分'}
      {w.rateCount > 0 && <small>({format(w.rateCount)})</small>}
    </span>
  )
}

const Menu = ({ work: w, actions: a }: { work: Work; actions: Actions }) => {
  const [open, set] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!open) return
    const outside = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) set(false)
    }
    const key = (e: KeyboardEvent) => {
      if (e.key === 'Escape') set(false)
    }
    document.addEventListener('pointerdown', outside)
    document.addEventListener('keydown', key)
    return () => {
      document.removeEventListener('pointerdown', outside)
      document.removeEventListener('keydown', key)
    }
  }, [open])
  return (
    <div
      className="quick"
      ref={ref}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) set(false)
      }}
    >
      <button className="more" aria-label="作品操作" aria-expanded={open} onClick={() => set(!open)}>
        <Ellipsis size={18} />
      </button>
      {open && (
        <div className="menu" onClick={() => set(false)}>
          <a href={workUrl(w)} target="_blank" rel="noreferrer">
            <ExternalLink />
            前往 DLsite
          </a>
          <button onClick={() => a.favorite(w)}>
            <Heart />
            {a.saved.includes(w.index) ? '取消收藏' : '收藏作品'}
          </button>
          <button onClick={() => a.similar(w)}>
            <Sparkles />
            查找相似作品
          </button>
          <hr />
          <button onClick={() => a.block(w, 'ids')}>
            <EyeOff />
            屏蔽此作品
          </button>
          <button onClick={() => a.block(w, 'makers')}>
            <Ban />
            屏蔽此社团
          </button>
        </div>
      )}
    </div>
  )
}

export const WorkCard = ({ work: w, actions: a }: { work: Work; actions: Actions }) => {
  const saved = a.saved.includes(w.index)
  return (
    <article className="work">
      <button className="work-main" onClick={() => a.detail(w)}>
        <div className="art">
          <Cover work={w} hide={a.hideAdult && w.ageCategory === 3} />
          {w.score != null && <span className="match">{Math.round(w.score * 100)}%</span>}
          {saved && <Heart className="saved-icon" size={17} fill="currentColor" />}
        </div>
        <div className="work-info">
          <h3 title={w.name}>{w.name}</h3>
          <p title={w.maker}>{w.maker}</p>
          <div className="work-meta">
            {a.labels.work_formats[w.type]?.name || w.type} · {w.registDate}
          </div>
          <div className="work-stats">
            <Rating w={w} />
            <strong>{price(w)}</strong>
          </div>
        </div>
      </button>
      <Menu work={w} actions={a} />
    </article>
  )
}

export const Detail = ({
  work: w,
  actions: a,
  close,
}: {
  work: Work
  actions: Actions
  close: () => void
}) => {
  const saved = a.saved.includes(w.index)
  return (
    <Modal title="作品详情" close={close} wide>
      <div className="details">
        <Cover work={w} hide={a.hideAdult && w.ageCategory === 3} />
        <div>
          <small>
            {w.index} · {a.labels.work_formats[w.type]?.name || w.type} · {ageNames[w.ageCategory - 1]}
          </small>
          <h2>{w.name}</h2>
          <p>{w.maker}</p>
          <div className="work-stats">
            <Rating w={w} />
            <strong>{price(w)}</strong>
          </div>
        </div>
      </div>
      <div className="metadata">
        <span>发售 {w.registDate}</span>
        <span>下载 {format(w.dlCount)}</span>
        <span>评论 {format(w.reviewCount)}</span>
      </div>
      <div className="pills">
        {w.tags.map((id) => (
          <span className="tag" key={id}>
            {a.labels.genres[id]?.name || id}
          </span>
        ))}
      </div>
      <p className="description">{w.description || '暂无简介'}</p>
      <div className="actions">
        <button className="secondary" onClick={() => a.favorite(w)}>
          <Heart fill={saved ? 'currentColor' : 'none'} />
          {saved ? '取消收藏' : '收藏'}
        </button>
        <button
          className="secondary"
          onClick={() => {
            close()
            a.similar(w)
          }}
        >
          <Sparkles />
          找相似
        </button>
        <a className="primary" href={workUrl(w)} target="_blank" rel="noreferrer">
          前往 DLsite <ExternalLink />
        </a>
      </div>
    </Modal>
  )
}

export const Pagination = ({
  page,
  total,
  go,
}: {
  page: number
  total: number
  go: (n: number) => void
}) => {
  const pages = Math.ceil(total / pageSize)
  if (pages <= 1) return null
  const start = Math.max(1, Math.min(page - 2, pages - 4))
  const numbers = [
    ...new Set([1, ...Array.from({ length: Math.min(5, pages) }, (_, i) => start + i), pages]),
  ]
  return (
    <nav className="pagination" aria-label="翻页">
      <button aria-label="上一页" disabled={page === 1} onClick={() => go(page - 1)}>
        <ChevronLeft size={16} />
      </button>
      {numbers.map((n, i) => (
        <span key={n}>
          {n - numbers[i - 1] > 1 && <small>…</small>}
          <button aria-current={page === n ? 'page' : undefined} onClick={() => go(n)}>
            {n}
          </button>
        </span>
      ))}
      <button aria-label="下一页" disabled={page === pages} onClick={() => go(page + 1)}>
        <ChevronRight size={16} />
      </button>
    </nav>
  )
}
