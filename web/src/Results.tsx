import { useEffect, useMemo, useState } from "react";
import {
  ArrowDownWideNarrow,
  Heart,
  Layers3,
  LayoutGrid,
  List,
  LoaderCircle,
  PanelLeftOpen,
  SearchX,
  ShieldCheck,
  X,
} from "lucide-react";
import { getWorks, search, type Result, userError } from "./api";
import {
  defaultFilters,
  emptyFilters,
  emptyRules,
  format,
  orderWorks,
  pageSize,
  sorts,
  useStored,
  type Filters,
  type Rules,
  type Sort,
} from "./model";
import { Dropdown } from "./Dropdown";
import { LookupPanel } from "./LookupPanel";
import { activeChips } from "./Facets";
import { Pagination, WorkCard, type Actions } from "./Works";

type Props = {
  discover: boolean;
  filters: Filters;
  previewId: string;
  dismissPreview: () => void;
  rules: Rules;
  enabled: boolean;
  actions: Actions;
  toggleDrawer: () => void;
  openPresets: () => void;
  go: (filters: Filters) => void;
  change: (filters: Filters) => void;
};

// 普通搜索逐页查询。相似检索只请求一次排名，排序和翻页复用同一批作品。
const useResults = (
  filters: Filters,
  rules: Rules,
  sort: Sort,
  page: number,
  favorites?: string[],
) => {
  const [retry, setRetry] = useState(0);
  const similar = !favorites && filters.genres.length > 0;
  const serverPage = similar ? 1 : page;
  const serverSort = similar ? "similarity" : sort;
  const request = useMemo(
    () => ({ filters, rules, serverPage, serverSort, favorites, retry }),
    [filters, rules, serverPage, serverSort, favorites, retry],
  );
  const [response, setResponse] = useState<{
    request: typeof request;
    result?: Result;
    error?: string;
  }>();

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    const { filters, rules, serverPage, serverSort, favorites } = request;
    const load = async () => {
      try {
        const offset = (serverPage - 1) * pageSize;
        const result = favorites
          ? {
              items: await getWorks(
                favorites.slice(offset, offset + pageSize),
                signal,
              ),
              total: favorites.length,
            }
          : await search(filters, rules, serverSort, serverPage, signal);
        if (!signal.aborted) setResponse({ request, result });
      } catch (e) {
        if (!signal.aborted) setResponse({ request, error: userError(e) });
      }
    };
    // 连续移动滑块时合并请求。条件变化后立即撤下旧结果。
    const timer = setTimeout(load, favorites ? 0 : 120);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [request]);
  const { result, error } = response?.request === request ? response : {};
  const offset = (page - 1) * pageSize;
  const items = result?.items || [];
  const visible = similar
    ? orderWorks(items, sort).slice(offset, offset + pageSize)
    : items;
  return { result, visible, error, refresh: () => setRetry((n) => n + 1) };
};

export const Results = ({
  discover,
  filters,
  previewId,
  dismissPreview,
  rules,
  enabled,
  actions,
  toggleDrawer,
  openPresets,
  go,
  change,
}: Props) => {
  const [layout, setLayout] = useStored<"grid" | "list">("layout", "grid");
  const activeRules = enabled && discover ? rules : emptyRules;
  const lookupId = previewId || filters.reference;
  const similar = discover && filters.genres.length > 0;
  const mode = similar ? "similar" : "normal";
  const [sorting, setSorting] = useState<Record<typeof mode, Sort>>({
    similar: "similarity",
    normal: "latest",
  });
  const sort = sorting[mode];
  const [cursor, setCursor] = useState({
    page: 1,
    filters,
    rules: activeRules,
  });
  const page =
    cursor.filters === filters && cursor.rules === activeRules
      ? cursor.page
      : 1;
  const { result, visible, error, refresh } = useResults(
    filters,
    activeRules,
    sort,
    page,
    discover ? undefined : actions.saved,
  );
  const changePage = (page: number) => {
    setCursor({ page, filters, rules: activeRules });
    window.scrollTo(0, 0);
  };
  useEffect(() => {
    if (!result) return;
    const lastPage = Math.max(1, Math.ceil(result.total / pageSize));
    if (page > lastPage) changePage(lastPage);
  }, [page, result]);
  const ruleCount = Object.values(rules).reduce((n, r) => n + r.length, 0);
  const chips = activeChips(filters, actions.labels);
  return (
    <main className="results">
      {discover && lookupId && (
        <LookupPanel
          key={lookupId}
          id={lookupId}
          ranking={similar}
          rules={activeRules}
          actions={actions}
          dismiss={
            previewId
              ? dismissPreview
              : () => change({ ...filters, reference: "", genres: [] })
          }
          stopRanking={() => change({ ...filters, genres: [] })}
        />
      )}

      <div className="tools">
        <div className="heading">
          {discover && (
            <button
              className="secondary reveal"
              onClick={() => toggleDrawer()}
              aria-label="筛选条件"
            >
              <PanelLeftOpen size={17} />
              筛选
            </button>
          )}
          <div>
            <h1>{discover ? (similar ? "相似作品" : "发现作品") : "收藏夹"}</h1>
            <p aria-live="polite">
              {error
                ? "查询失败"
                : !result
                  ? "正在检索…"
                  : similar
                    ? format(result.candidates || 0) +
                      " 部候选 · 推荐 " +
                      result.total +
                      " 部"
                    : format(result.total) +
                      (discover ? " 个搜索结果" : " 部已收藏作品")}
            </p>
          </div>
        </div>
        <div className="tool-buttons">
          {discover && (
            <>
              <button
                className="secondary"
                onClick={openPresets}
                aria-label="筛选预设"
              >
                <Layers3 />
                <span>筛选预设</span>
              </button>
              <Dropdown
                className="sort"
                label="排序"
                icon={<ArrowDownWideNarrow size={16} />}
                value={sort}
                options={Object.entries(
                  similar ? { similarity: "相关度排序", ...sorts } : sorts,
                )}
                onChange={(value) => {
                  setSorting({ ...sorting, [mode]: value as Sort });
                  changePage(1);
                }}
              />
            </>
          )}
          <div className="modes">
            <button
              aria-label="网格视图"
              aria-pressed={layout === "grid"}
              onClick={() => setLayout("grid")}
            >
              <LayoutGrid />
            </button>
            <button
              aria-label="列表视图"
              aria-pressed={layout === "list"}
              onClick={() => setLayout("list")}
            >
              <List />
            </button>
          </div>
        </div>
      </div>
      {discover && (
        <>
          <div className="pills applied">
            {chips.map(({ name, reset, kind }, i) => (
              <button
                key={i}
                className={kind}
                onClick={() =>
                  change({ ...filters, reference: lookupId, ...reset })
                }
                title={name}
              >
                <span>{name}</span>
                <X size={13} />
              </button>
            ))}
            <a
              className={"rule-chip" + (enabled ? " enabled" : "")}
              href="#blocks"
            >
              <ShieldCheck size={14} />
              {enabled ? "已启用屏蔽" : "屏蔽已暂停"} · {ruleCount}
            </a>
            {chips.length > 0 && (
              <button className="clear" onClick={() => change(emptyFilters)}>
                清空条件
              </button>
            )}
          </div>
        </>
      )}
      {error ? (
        <div className="empty">
          <SearchX />
          <h2>{error}</h2>
          <button className="secondary" onClick={refresh}>
            重新加载
          </button>
        </div>
      ) : !result ? (
        <div className="empty">
          <LoaderCircle className="spin" />
          正在读取作品库…
        </div>
      ) : !visible.length ? (
        <div className="empty">
          {discover ? <SearchX /> : <Heart />}
          <h2>{discover ? "没有符合条件的作品" : "还没有收藏作品"}</h2>
          <p>
            {discover
              ? "试试减少筛选条件，或检查屏蔽规则。"
              : "在作品卡片右上角打开菜单，即可添加收藏。"}
          </p>
          <button className="primary" onClick={() => go(defaultFilters)}>
            {discover ? "重置筛选" : "发现作品"}
          </button>
        </div>
      ) : (
        <div className={"works " + layout}>
          {visible.map((w) => (
            <WorkCard key={w.index} work={w} actions={actions} />
          ))}
        </div>
      )}
      {result && !error && (
        <Pagination page={page} total={result.total} go={changePage} />
      )}
    </main>
  );
};
