import {
  pageSize,
  type Filters,
  type Labels,
  type Info,
  type Work,
  type Rules,
  type Sort,
} from './model'

type Envelope = { state: string; message?: string }
export const userError = (err: unknown) =>
  err instanceof Error && !(err instanceof TypeError) ? err.message : '服务暂时不可用，请稍后重试。'

const request = async <T>(url: string, signal?: AbortSignal, body?: object): Promise<T> => {
  const response = await fetch('/api/' + url, {
    signal,
    ...(body && {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    }),
  })
  if (!response.ok) {
    if (response.status === 429) {
      const seconds = Number(response.headers.get('Retry-After')) || 1
      throw new Error(`请求过于频繁，请在 ${seconds} 秒后重试。`)
    }
    if (response.status === 503 && url === 'similarity')
      throw new Error('相似作品查询繁忙，请稍后重试。')
    if (response.status === 422) throw new Error('筛选参数有误，请检查输入的编号和范围。')
    throw new Error('请求失败 (' + response.status + ')，请稍后重试。')
  }
  const data: T & Envelope = await response.json()
  if (data.state === 'error' && data.message !== 'No similar works found.') {
    throw new Error(
      data.message === 'Invalid query.'
        ? '同一标签不能同时包含和排除。'
        : '暂时无法查询作品，请检查筛选条件或稍后重试。',
    )
  }
  return data
}

export const getInfo = () => request<Info>('info')
const fetchLocale = async (language: string, signal: AbortSignal) =>
  (await request<{ locale: Labels }>('locale/' + language, signal)).locale

export const getLocale = async (language: string, signal: AbortSignal): Promise<Labels> => {
  if (language === 'ja_JP') return fetchLocale(language, signal)
  // 作品可能先于多语目录出现新标签。优先展示当前语言，缺失时保留可检索的日文名。
  const [localized, original] = await Promise.all([
    fetchLocale(language, signal),
    fetchLocale('ja_JP', signal).catch(() => undefined),
  ])
  return { ...localized, genres: { ...original?.genres, ...localized.genres } }
}

export const getWorks = async (ids: string[], signal?: AbortSignal): Promise<Work[]> => {
  const works: Work[] = []
  for (let i = 0; i < ids.length; i += 48) {
    const batch = ids.slice(i, i + 48)
    const params = new URLSearchParams(batch.map((id) => ['rj_id', id]))
    const data = await request<{ works: Record<string, Work> }>('works?' + params, signal)
    for (const id of batch) if (data.works[id]?.index) works.push(data.works[id])
  }
  return works
}

export type Result = { items: Work[]; total: number; candidates?: number }
export const search = async (
  f: Filters,
  rules: Rules,
  sort: Sort,
  page: number,
  signal: AbortSignal,
): Promise<Result> => {
  const common = {
    ages: f.ages,
    date: f.date || undefined,
    max_price: f.price,
    min_rate: f.rate,
    min_downloads: f.downloads,
    blocked_ids: rules.ids,
    blocked_genres: rules.genres,
    blocked_makers: rules.makers,
    blocked_keywords: rules.keywords,
  }
  if (!f.genres.length) {
    const data = await request<{ result: Work[]; info: { length: number } }>('search', signal, {
      ...common,
      query: f.query,
      page,
      page_size: pageSize,
      sort: sort === 'similarity' ? 'popular' : sort,
      categories: f.categories,
      included_genres: f.included,
      excluded_genres: f.excluded,
      excluded_options: f.options,
    })
    return { items: data.result ?? [], total: data.info.length }
  }
  const data = await request<{ result?: [string, number][]; info?: { length: number } }>(
    'similarity',
    signal,
    {
      ...common,
      date: f.date ? new Date(f.date + 'T00:00:00').toISOString() : undefined,
      genres: f.genres.join('+'),
      rj_id: f.reference || null,
      categories: f.categories.join('+') || null,
      included_genres: f.included.join('+') || null,
      excluded_genres: f.excluded.join('+') || null,
      excluded_options: f.options.join('+') || null,
      excluded_low_rate: false,
      weight_func: f.weight,
      dlcount: f.popularity,
    },
  )
  const scores = new Map(data.result)
  const items = await getWorks([...scores.keys()], signal)
  return {
    items: items.map((item) => ({ ...item, score: scores.get(item.index) })),
    total: items.length,
    candidates: data.info?.length ?? 0,
  }
}
