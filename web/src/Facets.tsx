import { useState } from "react";
import {
  BookmarkPlus,
  Check,
  ChevronLeft,
  ListFilter,
  Plus,
  RotateCcw,
  X,
} from "lucide-react";
import {
  type Filters,
  type Labels,
  ageNames,
  defaultFilters,
  format,
  options,
  toggle,
} from "./model";
import { Dropdown } from "./Dropdown";
import { Picker, Section } from "./ui";

const weightOptions = [
  ["4", "全部属性等权"],
  ["1", "降低热门属性权重"],
  ["2", "降低冷门属性权重"],
  ["3", "优先中等热度属性"],
] as const;

const groupTitles = {
  categories: "作品类型",
  genres: "相似属性",
  included: "必须包含",
  excluded: "必须排除",
};
type Group = keyof typeof groupTitles;
const groups = Object.keys(groupTitles) as Group[];
export const maxTags = {
  categories: 100,
  genres: 10,
  included: 5,
  excluded: 5,
};

export const Range = ({
  title,
  min = 0,
  max,
  step,
  value,
  display,
  change,
}: {
  title: string;
  min?: number;
  max: number;
  step: number;
  value: number;
  display: string;
  change: (v: number) => void;
}) => {
  const percent = (100 * (value - min)) / (max - min);
  return (
    <label className="range">
      <span>
        {title}
        <b>{display}</b>
      </span>
      <input
        aria-label={title}
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        style={{
          background:
            "linear-gradient(to right, var(--accent) " +
            percent +
            "%, var(--line) " +
            percent +
            "%)",
        }}
        onChange={(e) => change(Number(e.target.value))}
      />
    </label>
  );
};

type Props = {
  filters: Filters;
  labels: Labels;
  change: (filters: Filters) => void;
  collapse: () => void;
  save: () => void;
  similar: () => void;
};
export const Facets = ({
  filters: f,
  labels,
  change,
  collapse,
  save,
  similar,
}: Props) => {
  const [pick, setPick] = useState<Group>();
  const update = (part: Partial<Filters>) => change({ ...f, ...part });
  const select = (group: Group, ids: string[]) => {
    const next = { ...f, [group]: ids };
    if (group === "included")
      next.excluded = f.excluded.filter((id) => !ids.includes(id));
    if (group === "excluded")
      next.included = f.included.filter((id) => !ids.includes(id));
    if (group === "genres") {
      if (ids.length) next.query = "";
      else next.reference = "";
    }
    change(next);
  };
  return (
    <aside className="facets">
      <div className="facet-header">
        <ListFilter size={18} />
        <h2>筛选条件</h2>
        <button className="link" onClick={() => change(defaultFilters)}>
          <RotateCcw size={13} />
          重置
        </button>
        <button className="icon" aria-label="收起筛选栏" onClick={collapse}>
          <ChevronLeft size={18} />
        </button>
      </div>
      <div className="facet-scroll">
        {groups.map((key) => (
          <Section key={key} title={groupTitles[key]} badge={f[key].length}>
            <div className={"pills " + key}>
              {f[key].map((id) => (
                <button
                  key={id}
                  onClick={() => select(key, toggle(f[key], id))}
                >
                  {(key === "categories" ? labels.work_formats : labels.genres)[
                    id
                  ]?.name || id}
                  <X size={12} />
                </button>
              ))}
              <button className="add" onClick={() => setPick(key)}>
                <Plus size={14} />
                {key === "categories"
                  ? "添加类型"
                  : key === "genres"
                    ? "添加属性"
                    : "添加标签"}
              </button>
              {key === "genres" && (
                <button className="add" onClick={similar}>
                  从 RJ 选择
                </button>
              )}
            </div>
            {key === "genres" && f.genres.length > 0 && (
              <>
                <Dropdown
                  label="属性权重"
                  value={String(f.weight)}
                  options={weightOptions}
                  onChange={(value) => update({ weight: Number(value) })}
                />
                <Range
                  title="下载量权重"
                  max={100}
                  step={10}
                  value={f.popularity}
                  display={
                    f.popularity === 50
                      ? "中性"
                      : (f.popularity < 50 ? "偏冷门 " : "偏热门 ") +
                        f.popularity
                  }
                  change={(popularity) => update({ popularity })}
                />
              </>
            )}
          </Section>
        ))}
        <Section title="年龄分区">
          <div className="pills age-options">
            {ageNames.map((name, i) => (
              <button
                key={name}
                aria-pressed={f.ages[i] === "1"}
                className={f.ages[i] === "1" ? "selected" : ""}
                onClick={() => {
                  const ages = f.ages.split("");
                  ages[i] = ages[i] === "1" ? "0" : "1";
                  update({ ages: ages.join("") });
                }}
              >
                {f.ages[i] === "1" && <Check size={13} />}
                {name}
              </button>
            ))}
          </div>
          <small>可多选，不选择时包含全部分区</small>
        </Section>
        <Section title="发售日期">
          <label className="date-row">
            起始
            <input
              aria-label="起始日期"
              type="date"
              value={f.date}
              onChange={(e) => update({ date: e.target.value })}
            />
          </label>
        </Section>
        <Section title="价格范围">
          <Range
            title="最高价格"
            max={10100}
            step={100}
            value={f.price ?? 10100}
            display={
              f.price === null
                ? "不限"
                : f.price === 0
                  ? "免费"
                  : "¥" + format(f.price)
            }
            change={(n) => update({ price: n === 10100 ? null : n })}
          />
        </Section>
        <Section title="评分与销量">
          <Range
            title="最低评分"
            max={50}
            step={5}
            value={f.rate}
            display={f.rate ? (f.rate / 10).toFixed(1) + " 星" : "不限"}
            change={(rate) => update({ rate })}
          />
          <Range
            title="最低下载量"
            max={10000}
            step={100}
            value={f.downloads}
            display={f.downloads ? format(f.downloads) : "不限"}
            change={(downloads) => update({ downloads })}
          />
        </Section>
        <Section title="排除选项" open={true} badge={f.options.length}>
          <div className="pills excluded exclusion-options">
            {Object.entries(options).map(([id, name]) => (
              <button
                key={id}
                aria-pressed={f.options.includes(id)}
                className={f.options.includes(id) ? "selected" : "inactive"}
                onClick={() => {
                  update({ options: toggle(f.options, id) });
                }}
              >
                <Check size={13} aria-hidden="true" />
                {name}
              </button>
            ))}
          </div>
        </Section>
      </div>
      <div className="facet-actions">
        <button className="secondary" onClick={save}>
          <BookmarkPlus size={17} />
          保存为预设
        </button>
        <button className="primary drawer-done" onClick={collapse}>
          查看结果
        </button>
      </div>
      {pick && (
        <Picker
          title={groupTitles[pick]}
          items={pick === "categories" ? labels.work_formats : labels.genres}
          selected={f[pick]}
          max={maxTags[pick]}
          live
          save={(ids) => select(pick, ids)}
          close={() => setPick(undefined)}
        />
      )}
    </aside>
  );
};

export const activeChips = (f: Filters, l: Labels) => {
  const chips: { name: string; reset: Partial<Filters>; kind?: Group }[] = [];
  if (f.query) chips.push({ name: f.query, reset: { query: "" } });
  if (f.reference && f.genres.length)
    chips.push({ name: f.reference, reset: { reference: "", genres: [] } });
  for (const key of groups) {
    for (const id of f[key]) {
      const title =
        (key === "categories" ? l.work_formats : l.genres)[id]?.name || id;
      chips.push({
        name:
          (key === "included"
            ? "包含 "
            : key === "excluded"
              ? "排除 "
              : key === "genres"
                ? "相似 "
                : "") + title,
        kind: key,
        reset: {
          [key]: toggle(f[key], id),
          ...(key === "genres" && f[key].length === 1 ? { reference: "" } : {}),
        },
      });
    }
  }
  if (f.date) chips.push({ name: f.date + " 起", reset: { date: "" } });
  if (f.price != null)
    chips.push({ name: "≤ ¥" + format(f.price), reset: { price: null } });
  if (f.rate)
    chips.push({
      name: "≥ " + (f.rate / 10).toFixed(1) + " 星",
      reset: { rate: 0 },
    });
  if (f.downloads)
    chips.push({
      name: "下载 ≥ " + format(f.downloads),
      reset: { downloads: 0 },
    });
  if (f.ages !== "000")
    chips.push({
      name: ageNames.filter((_, i) => f.ages[i] === "1").join(" / "),
      reset: { ages: "000" },
    });
  if (f.options.length)
    chips.push({
      name: "已排除 " + f.options.length + " 类",
      reset: { options: [] },
    });
  return chips;
};
