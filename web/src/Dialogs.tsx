import { useState } from 'react'
import { Check, SlidersHorizontal, Sparkles } from 'lucide-react'
import { Dropdown } from './Dropdown'
import { Modal } from './ui'
import { format, type Info } from './model'

export const SimilarDialog = ({
  close,
  submit,
  manual,
  looking,
  lookupError,
}: {
  close: () => void
  submit: (id: string) => void
  manual: () => void
  looking: boolean
  lookupError: string
}) => {
  const [lookup, setLookup] = useState('')
  return (
    <Modal title="查找相似作品" close={close}>
      <p className="muted">输入 RJ 编号提取相似属性。推荐结果沿用当前筛选条件。</p>
      <form
        onSubmit={(e) => {
          e.preventDefault()
          submit(lookup)
        }}
      >
        <input
          data-focus
          placeholder="例如 RJ285861 或 285861"
          value={lookup}
          onChange={(e) => setLookup(e.target.value)}
        />
        {lookupError && <p className="error">{lookupError}</p>}
        <div className="actions">
          <button className="link" type="button" onClick={manual}>
            <SlidersHorizontal size={16} />
            手动选属性
          </button>
          <button className="primary" disabled={looking}>
            <Sparkles />
            查找相似
          </button>
        </div>
      </form>
    </Modal>
  )
}

const languages = {
  zh_CN: '简体中文',
  zh_TW: '繁體中文',
  ja_JP: '日本語',
  en_US: 'English',
  ko_KR: '한국어',
}

export const Settings = ({
  info,
  language,
  setLanguage,
  hideAdult,
  setHide,
  enabled,
  setEnabled,
  close,
}: {
  info?: Info
  language: string
  setLanguage: (v: string) => void
  hideAdult: boolean
  setHide: (v: boolean) => void
  enabled: boolean
  setEnabled: (v: boolean) => void
  close: () => void
}) => {
  return (
    <Modal title="设置" close={close}>
      <div className="setting">
        <span>标签与分类语言</span>
        <Dropdown
          label="标签与分类语言"
          value={language}
          options={Object.entries(languages)}
          onChange={setLanguage}
        />
      </div>
      <button
        className="setting switch-row"
        role="switch"
        aria-checked={hideAdult}
        onClick={() => setHide(!hideAdult)}
      >
        隐藏 R18 封面
        <i />
      </button>
      <button
        className="setting switch-row"
        role="switch"
        aria-checked={enabled}
        onClick={() => setEnabled(!enabled)}
      >
        启用全局屏蔽
        <i />
      </button>
      {info && (
        <p className="muted">
          收录 {format(info.length)} 部作品 · 数据更新于 {info.time.slice(0, 10)}
        </p>
      )}
      <p className="muted">收藏、预设、屏蔽规则与搜索记录仅保存在当前浏览器。</p>
      <div className="actions">
        <button className="primary" onClick={close}>
          <Check />
          完成
        </button>
      </div>
    </Modal>
  )
}
