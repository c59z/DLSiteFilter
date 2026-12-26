import { useState } from 'react'
import { ArrowRight, Bookmark, Check, Layers3, Plus, ShieldCheck, Trash2, X } from 'lucide-react'
import {
  rjID,
  ruleNames,
  type Filters,
  type Labels,
  type Preset,
  type Rules,
  type RuleType,
} from './model'
import { Modal, Picker } from './ui'
import { activeChips } from './Facets'

const prompts = {
  ids: '作品编号，例如 RJ285861 或 285861',
  makers: '完整社团名称',
  genres: '选择标签',
  keywords: '标题或社团名称中出现的关键词',
}
export const BlockManager = ({
  rules,
  labels,
  update,
  enabled,
  toggleEnabled,
}: {
  rules: Rules
  labels: Labels
  update: (r: Rules) => void
  enabled: boolean
  toggleEnabled: () => void
}) => {
  const [tab, choose] = useState<RuleType>('ids')
  const [value, input] = useState('')
  const [picker, show] = useState(false)
  const [error, warn] = useState('')
  const list = rules[tab]
  const change = (next: string[]) => {
    update({ ...rules, [tab]: next })
    input('')
    warn('')
  }
  const add = () => {
    const id = tab === 'ids' ? rjID(value) : value.trim()
    if (!id) return warn(tab === 'ids' ? '请输入 6 位或 8 位作品编号。' : '请填写屏蔽内容。')
    if (list.includes(id)) return warn('该规则已经存在。')
    if (list.length >= 200) return warn('此类屏蔽规则已达到 200 条。')
    change([id, ...list])
  }
  return (
    <main className="collection">
      <div className="row-title">
        <div>
          <h1>屏蔽管理</h1>
          <p className="muted">规则保存在此浏览器，应用于作品发现和相似搜索。</p>
        </div>
        <button className="switch-row" onClick={toggleEnabled} role="switch" aria-checked={enabled}>
          <i />
          {enabled ? '已启用' : '已暂停'}
        </button>
      </div>
      <div className="rule-panel">
        <nav className="rule-tabs">
          {(Object.keys(ruleNames) as RuleType[]).map((k) => (
            <button
              key={k}
              aria-pressed={tab === k}
              onClick={() => {
                choose(k)
                input('')
                warn('')
              }}
            >
              {ruleNames[k]} <small>{rules[k].length}</small>
            </button>
          ))}
        </nav>
        <form
          className="rule-form"
          onSubmit={(e) => {
            e.preventDefault()
            if (tab === 'genres') show(true)
            else add()
          }}
        >
          {tab === 'genres' ? (
            <span className="muted">包含任一已选标签的作品将被隐藏。</span>
          ) : (
            <input
              placeholder={prompts[tab]}
              value={value}
              maxLength={256}
              onChange={(e) => input(e.target.value)}
            />
          )}
          <button className="primary">
            <Plus />
            {tab === 'genres' ? '选择标签' : '添加规则'}
          </button>
        </form>
        {error && <p className="error">{error}</p>}
        <div className="rule-list">
          {list.length === 0 ? (
            <div className="empty">
              <ShieldCheck />
              <h2>还没有屏蔽{ruleNames[tab]}</h2>
            </div>
          ) : (
            list.map((item) => (
              <div key={item}>
                <span>{tab === 'genres' ? labels.genres[item]?.name || item : item}</span>
                <button className="link" onClick={() => change(list.filter((x) => x !== item))}>
                  <X size={15} />
                  解除屏蔽
                </button>
              </div>
            ))
          )}
        </div>
      </div>
      {picker && (
        <Picker
          title="屏蔽标签"
          items={labels.genres}
          selected={list}
          max={200}
          save={change}
          close={() => show(false)}
        />
      )}
    </main>
  )
}

export const Presets = ({
  list,
  recent,
  clearRecent,
  update,
  apply,
  close,
  initial,
  labels,
}: {
  list: Preset[]
  recent: Preset[]
  clearRecent: () => void
  update: (p: Preset[]) => void
  apply: (f: Filters) => void
  close: () => void
  initial?: Filters
  labels: Labels
}) => {
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const store = () => {
    if (!initial || !name.trim()) return
    if (list.some((p) => p.name === name.trim())) return setError('已有同名预设，请换一个名称。')
    update([{ name: name.trim(), filters: initial }, ...list])
    close()
  }
  return (
    <Modal title={initial ? '保存筛选预设' : '筛选预设'} close={close}>
      {initial && (
        <form
          onSubmit={(e) => {
            e.preventDefault()
            store()
          }}
        >
          <input
            data-focus
            placeholder="为这组筛选条件命名"
            maxLength={40}
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          {error && <p className="error">{error}</p>}
          <p className="muted preview">
            {activeChips(initial, labels)
              .map((c) => c.name)
              .join(' · ') || '全部作品'}
          </p>
          <div className="actions">
            <button className="primary" disabled={!name.trim()}>
              <Check />
              保存预设
            </button>
          </div>
        </form>
      )}
      {!initial && (
        <>
          {list.length === 0 && !recent.length && (
            <div className="empty">
              <Layers3 />
              <h2>还没有筛选预设</h2>
              <p>在筛选栏底部点击书签图标，即可保存常用条件。</p>
            </div>
          )}
          <div className="preset-list">
            {list.map((p) => (
              <div key={p.name}>
                <button onClick={() => apply(p.filters)}>
                  <Bookmark size={18} />
                  <span>
                    <strong>{p.name}</strong>
                    <small>
                      {activeChips(p.filters, labels)
                        .map((c) => c.name)
                        .join(' · ') || '全部作品'}
                    </small>
                  </span>
                  <ArrowRight size={18} />
                </button>
                <button
                  className="icon"
                  title="删除预设"
                  onClick={() => update(list.filter((x) => x !== p))}
                >
                  <Trash2 size={17} />
                </button>
              </div>
            ))}
          </div>
          {recent.length > 0 && (
            <>
              <div className="row-title">
                <h3>最近使用的筛选</h3>
                <button className="link" onClick={clearRecent}>
                  清空记录
                </button>
              </div>
              <div className="preset-list">
                {recent.map(({ name, filters }, i) => (
                  <div key={i}>
                    <button onClick={() => apply(filters)}>
                      <span>
                        <strong title={name}>{name}</strong>
                      </span>
                      <ArrowRight size={18} />
                    </button>
                  </div>
                ))}
              </div>
            </>
          )}
        </>
      )}
    </Modal>
  )
}
