import { useEffect, useState } from 'react'
import { Heart, LoaderCircle, Search, Sparkles, X } from 'lucide-react'
import { getWorks, userError } from './api'
import { ageNames, matchesRule, price, type Rules, type Work } from './model'
import { Cover, Rating, type Actions } from './Works'

type Props = {
  id: string
  ranking: boolean
  rules: Rules
  actions: Actions
  dismiss: () => void
  stopRanking: () => void
}

// 按编号查看的作品独立于下方列表。修改列表条件无需重新读取这部作品。
export const LookupPanel = ({ id, ranking, rules, actions, dismiss, stopRanking }: Props) => {
  const [work, setWork] = useState<Work>()
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    setError('')
    getWorks([id], controller.signal)
      .then(([item]) => {
        if (controller.signal.aborted) return
        if (item) setWork(item)
        else setError(id + ' 暂未收录。请检查作品编号。')
      })
      .catch((e) => {
        if (!controller.signal.aborted) setError(userError(e))
      })
    return () => controller.abort()
  }, [id, retry])
  const saved = actions.saved.includes(id)
  const blocked = work && matchesRule(work, rules)
  const label = ranking ? '参考作品' : '编号查询'
  return (
    <section className="lookup" aria-label={label} aria-live="polite">
      <button className="icon lookup-dismiss" aria-label="关闭编号查询" onClick={dismiss}>
        <X size={18} />
      </button>
      {error ? (
        <div className="lookup-message">
          <Search size={18} />
          {error}
          <button className="link" onClick={() => setRetry((n) => n + 1)}>
            重试
          </button>
        </div>
      ) : !work ? (
        <div className="lookup-message">
          <LoaderCircle className="spin" size={18} />
          正在查找 {id}…
        </div>
      ) : blocked ? (
        <div className="lookup-message">
          {id} 已被屏蔽。
          <a className="link" href="#blocks">
            管理屏蔽规则
          </a>
        </div>
      ) : (
        <>
          <button className="lookup-art" aria-label="查看作品详情" onClick={() => actions.detail(work)}>
            <Cover work={work} hide={actions.hideAdult && work.ageCategory === 3} />
          </button>
          <div className="lookup-info">
            <div className="lookup-kicker">
              {ranking ? <Sparkles size={15} /> : <Search size={15} />}
              {label}
              <b>{id}</b>
              <span>{ageNames[work.ageCategory - 1]}</span>
            </div>
            <h2>
              <button onClick={() => actions.detail(work)}>{work.name}</button>
            </h2>
            <div className="lookup-meta">
              <span>{work.maker}</span>
              <span>{actions.labels.work_formats[work.type]?.name || work.type}</span>
              <span>{work.registDate}</span>
              <Rating w={work} />
              <strong>{price(work)}</strong>
            </div>
            <div className="pills lookup-tags">
              {work.tags.map((tag) => (
                <span className="tag" key={tag}>
                  {actions.labels.genres[tag]?.name || tag}
                </span>
              ))}
            </div>
          </div>
          <div className="lookup-actions">
            <button className="secondary" onClick={() => actions.detail(work)}>
              查看详情
            </button>
            <button className="secondary" onClick={() => actions.favorite(work)} aria-pressed={saved}>
              <Heart fill={saved ? 'currentColor' : 'none'} />
              {saved ? '已收藏' : '收藏'}
            </button>
            {ranking ? (
              <button className="secondary" onClick={stopRanking}>
                退出相似推荐
              </button>
            ) : (
              <button
                className="primary"
                onClick={() => actions.similar(work)}
                disabled={!work.tags.length}
              >
                <Sparkles />
                {work.tags.length ? '查找相似作品' : '暂无可用标签'}
              </button>
            )}
          </div>
        </>
      )}
    </section>
  )
}
