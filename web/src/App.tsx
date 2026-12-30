import { useEffect, useMemo, useRef, useState } from 'react'
import { Compass, Heart, CircleHelp, Settings2, ShieldCheck } from 'lucide-react'
import { getInfo, getLocale, getWorks, userError } from './api'
import {
  defaultFilters,
  emptyRules,
  matchesRule,
  rjID,
  toggle,
  useStored,
  type Filters,
  type Info,
  type Labels,
  type Preset,
  type Rules,
  type RuleType,
  type Work,
} from './model'
import { Facets, activeChips } from './Facets'
import { BlockManager, Presets } from './Library'
import { Detail, type Actions } from './Works'
import { Modal, SearchBox } from './ui'
import { Results } from './Results'
import { Settings, SimilarDialog } from './Dialogs'
import { About } from './About'

const navigation = [
  { id: 'discover', name: '作品发现', icon: Compass },
  { id: 'saved', name: '收藏夹', icon: Heart },
  { id: 'blocks', name: '屏蔽管理', icon: ShieldCheck },
  { id: 'about', name: '关于', icon: CircleHelp },
]
const readRoute = () => navigation.find((item) => item.id === location.hash.slice(1))?.id || 'discover'
const noLabels: Labels = { genres: {}, work_formats: {} }
type DialogName = 'settings' | 'similar' | 'presets' | 'save'
const isMobile = () => window.matchMedia('(max-width: 820px)').matches

export const App = () => {
  const [route, setRoute] = useState(readRoute)
  const [info, setInfo] = useState<Info>()
  const [labels, setLabels] = useState<Labels>(noLabels)
  const [language, setLanguage] = useStored('language', 'zh_CN')
  const [hideAdult, setHide] = useStored('hideAdult', false)
  const [favorites, setFavorites] = useStored<string[]>('favorites', [])
  const [rules, setRules] = useStored<Rules>('rules', emptyRules)
  const [enabled, setEnabled] = useStored('blocking', true)
  const [presets, setPresets] = useStored<Preset[]>('presets', [])
  const [recent, setRecent] = useStored<Preset[]>('recent', [])
  const [listFilters, setListFilters] = useState(defaultFilters)
  const [previewId, setPreviewId] = useState('')
  // 预设和最近记录需要保留预览编号，普通列表查询只依赖筛选条件。
  const filters = useMemo(
    () => (previewId ? { ...listFilters, reference: previewId } : listFilters),
    [listFilters, previewId],
  )
  const [drawer, showDrawer] = useState(!isMobile())
  const [modal, setModal] = useState<DialogName>()
  const [detail, showDetail] = useState<Work>()
  const [toast, notify] = useState('')
  const [looking, setLooking] = useState(false)
  const [lookupError, setLookupError] = useState('')
  const [confirmBlock, confirm] = useState<{ work: Work; key: 'ids' | 'makers' }>()
  const pending = useRef<AbortController | null>(null)
  const discover = route === 'discover'
  const effectiveRules = enabled ? rules : emptyRules
  const close = () => setModal(undefined)
  const openSimilar = () => {
    setLookupError('')
    setModal('similar')
  }

  useEffect(() => {
    const navigate = () => {
      pending.current?.abort()
      setLooking(false)
      setRoute(readRoute())
      close()
      showDetail(undefined)
      window.scrollTo(0, 0)
      if (isMobile()) showDrawer(false)
      confirm(undefined)
    }
    const warn = () => notify('浏览器存储不可用，刷新后更改将丢失。')
    const media = window.matchMedia('(max-width: 820px)')
    const update = () => showDrawer(!media.matches)
    const escape = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && media.matches && !document.querySelector('dialog[open]'))
        showDrawer(false)
    }
    media.addEventListener('change', update)
    window.addEventListener('keydown', escape)
    window.addEventListener('hashchange', navigate)
    window.addEventListener('storage-unavailable', warn)
    return () => {
      media.removeEventListener('change', update)
      window.removeEventListener('keydown', escape)
      window.removeEventListener('hashchange', navigate)
      window.removeEventListener('storage-unavailable', warn)
    }
  }, [])
  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(() => notify(''), 3000)
    return () => clearTimeout(timer)
  }, [toast])
  useEffect(() => {
    getInfo()
      .then(setInfo)
      .catch(() => notify('无法读取作品库信息'))
  }, [])
  useEffect(() => {
    const c = new AbortController()
    getLocale(language, c.signal)
      .then(setLabels)
      .catch(() => {
        if (!c.signal.aborted) notify('无法读取标签，请刷新重试。')
      })
    return () => c.abort()
  }, [language])
  // 连续拖动滑块时只记录最终条件，避免覆盖最近使用的其他搜索。
  useEffect(() => {
    const key = JSON.stringify(filters)
    if (key === JSON.stringify(defaultFilters)) return
    const title =
      filters.reference ||
      filters.query ||
      activeChips(filters, labels)
        .map((chip) => chip.name)
        .join(' · ')
    if (!title) return
    const timer = setTimeout(() => {
      setRecent((old) =>
        [{ name: title, filters }, ...old.filter((p) => JSON.stringify(p.filters) !== key)].slice(0, 3),
      )
    }, 600)
    return () => clearTimeout(timer)
  }, [filters, labels, setRecent])

  const changeFilters = (next: Filters) => {
    const preview = next.genres.length ? '' : next.reference
    setPreviewId(preview)
    setListFilters({ ...next, reference: preview ? '' : next.reference })
    window.scrollTo(0, 0)
  }

  const go = (next: Filters) => {
    pending.current?.abort()
    setLooking(false)
    changeFilters(next)
    close()
    showDetail(undefined)
    if (isMobile()) showDrawer(false)
    if (!discover) {
      history.pushState(null, '', '#discover')
      setRoute('discover')
    }
  }

  const submit = (value: string) => {
    const id = rjID(value)
    if (discover && !listFilters.genres.length && (id || (!value && previewId))) {
      setPreviewId(id)
      window.scrollTo(0, 0)
      return
    }
    // 编号只定位作品。保留当前筛选条件，用户主动查相似后才启用标签排名。
    go({ ...filters, query: id ? '' : value, reference: id, genres: [] })
  }

  const fromWork = (work: Work) => {
    if (matchesRule(work, effectiveRules)) return notify('该参考作品命中了屏蔽规则。')
    if (!work.tags.length) return notify('这部作品没有可用于推荐的标签。')
    go({ ...filters, query: '', reference: work.index, genres: work.tags.slice(0, 10) })
  }

  const lookupSimilar = async (value: string) => {
    const id = rjID(value)
    if (!id) {
      setLookupError('请输入 6 位或 8 位作品编号，可省略 RJ。')
      return
    }
    pending.current?.abort()
    const c = new AbortController()
    pending.current = c
    setLooking(true)
    setLookupError('')
    try {
      const [work] = await getWorks([id], c.signal)
      if (c.signal.aborted) return
      if (!work) throw new Error(id + ' 不在当前作品库中。')
      if (matchesRule(work, effectiveRules)) throw new Error('该参考作品命中了屏蔽规则。')
      if (!work.tags.length) throw new Error('这部作品没有可用于推荐的标签。')
      fromWork(work)
    } catch (e) {
      if (!c.signal.aborted) setLookupError(userError(e))
    } finally {
      if (!c.signal.aborted) setLooking(false)
    }
  }
  const actions: Actions = {
    labels,
    hideAdult,
    saved: favorites,
    detail: showDetail,
    similar: fromWork,
    favorite: (work) => {
      setFavorites((old) => (old.includes(work.index) ? toggle(old, work.index) : [work.index, ...old]))
      notify(favorites.includes(work.index) ? '已取消收藏' : '已添加到收藏夹')
    },
    block: (work, key) => confirm({ work, key }),
  }
  const updateRules = (next: Rules) => {
    setRules(next)
    window.scrollTo(0, 0)
  }
  const addBlock = (key: RuleType, value: string) => {
    if (rules[key].includes(value)) return notify('此规则已存在')
    if (rules[key].length >= 200) return notify('此类规则最多 200 条')
    updateRules({ ...rules, [key]: [value, ...rules[key]] })
    notify(enabled ? '已添加屏蔽规则' : '规则已添加，屏蔽当前已暂停')
  }
  return (
    <>
      <header className="topbar">
        <a className="brand" href="/" aria-label="返回默认作品列表">
          <img src="/static/mark.svg" alt="" />
          DL<span>filter</span>
        </a>
        <nav>
          {navigation.map(({ icon: Icon, name, id }) => (
            <a key={id} href={'#' + id} aria-current={id === route ? 'page' : undefined}>
              <Icon />
              {name}
            </a>
          ))}
        </nav>
        <SearchBox initial={discover ? filters.reference || filters.query : ''} submit={submit} />
        <button className="settings-link" onClick={() => setModal('settings')} aria-label="设置">
          <Settings2 />
          <span>设置</span>
        </button>
      </header>
      {route === 'about' && <About info={info} />}
      {route === 'blocks' && (
        <BlockManager
          rules={rules}
          labels={labels}
          enabled={enabled}
          update={updateRules}
          toggleEnabled={() => setEnabled(!enabled)}
        />
      )}
      {(discover || route === 'saved') && (
        <div className={'workspace' + (discover && drawer ? ' expanded' : '')}>
          {discover && (
            <>
              {drawer && (
                <button aria-label="关闭筛选栏" className="scrim" onClick={() => showDrawer(false)} />
              )}
              <Facets
                filters={filters}
                labels={labels}
                change={changeFilters}
                collapse={() => showDrawer(false)}
                save={() => setModal('save')}
                similar={openSimilar}
              />
            </>
          )}

          <Results
            key={route}
            discover={discover}
            actions={actions}
            filters={listFilters}
            previewId={previewId}
            dismissPreview={() => setPreviewId('')}
            enabled={enabled}
            rules={rules}
            go={go}
            change={changeFilters}
            toggleDrawer={() => showDrawer(!drawer)}
            openPresets={() => setModal('presets')}
          />
        </div>
      )}
      {modal === 'similar' && (
        <SimilarDialog
          close={() => {
            pending.current?.abort()
            setLooking(false)
            close()
          }}
          submit={lookupSimilar}
          manual={() => {
            close()
            showDrawer(true)
          }}
          looking={looking}
          lookupError={lookupError}
        />
      )}
      {modal === 'settings' && (
        <Settings
          info={info}
          language={language}
          setLanguage={setLanguage}
          hideAdult={hideAdult}
          setHide={setHide}
          enabled={enabled}
          setEnabled={setEnabled}
          close={close}
        />
      )}
      {(modal === 'presets' || modal === 'save') && (
        <Presets
          list={presets}
          recent={recent}
          clearRecent={() => setRecent([])}
          labels={labels}
          update={setPresets}
          apply={go}
          close={close}
          initial={modal === 'save' ? filters : undefined}
        />
      )}
      {detail && <Detail work={detail} actions={actions} close={() => showDetail(undefined)} />}
      {confirmBlock && (
        <Modal
          title={confirmBlock.key === 'ids' ? '屏蔽作品' : '屏蔽社团'}
          close={() => confirm(undefined)}
        >
          <p className="description">
            将「{confirmBlock.key === 'ids' ? confirmBlock.work.name : confirmBlock.work.maker}
            」加入屏蔽规则？可在屏蔽管理中解除。
          </p>
          <div className="actions">
            <button className="secondary" onClick={() => confirm(undefined)}>
              取消
            </button>
            <button
              className="primary"
              onClick={() => {
                const { work, key } = confirmBlock
                addBlock(key, key === 'ids' ? work.index : work.maker)
                confirm(undefined)
              }}
            >
              确认屏蔽
            </button>
          </div>
        </Modal>
      )}
      {(toast || looking) && (
        <div className="toast" role="status">
          {looking ? '正在读取作品…' : toast}
        </div>
      )}
    </>
  )
}
