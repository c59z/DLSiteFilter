import { useEffect, useState } from "react";

export type Work = {
  index: string;
  name: string;
  maker: string;
  makerId: string;
  price: number;
  type: string;
  tags: string[];
  options: string[];
  rate: number;
  rateCount: number;
  dlCount: number;
  reviewCount: number;
  siteId: string;
  registDate: string;
  description: string | null;
  ageCategory: number;
  fileType: string;
  score?: number;
};

export type Entry = { name: string; category: string; count?: number };
export type Labels = {
  genres: Record<string, Entry>;
  work_formats: Record<string, Entry>;
};
export type Info = { length: number; time: string };
export type Rules = {
  ids: string[];
  makers: string[];
  genres: string[];
  keywords: string[];
};
export const ruleNames = {
  ids: "作品",
  makers: "社团",
  genres: "标签",
  keywords: "关键词",
};
export type RuleType = keyof Rules;
export const emptyRules: Rules = {
  ids: [],
  makers: [],
  genres: [],
  keywords: [],
};
export const toggle = (list: string[], item: string) =>
  list.includes(item)
    ? list.filter((value) => value !== item)
    : [...list, item];

export const options: Record<string, string> = {
  AIG: "AI 生成",
  AIP: "部分 AI",
  GRO: "猎奇",
  MEN: "男同",
};
export const ageNames = ["全年龄", "R15", "R18"];
export const emptyFilters = {
  query: "",
  reference: "",
  categories: [] as string[],
  genres: [] as string[],
  included: [] as string[],
  excluded: [] as string[],
  ages: "000",
  date: "",
  price: null as number | null,
  rate: 0,
  downloads: 0,
  options: [] as string[],
  weight: 4,
  popularity: 50,
};
export type Filters = typeof emptyFilters;
export const defaultFilters: Filters = {
  ...emptyFilters,
  categories: ["SOU"],
  ages: "100",
  options: Object.keys(options),
};

export type Preset = { name: string; filters: Filters };
export const sorts = {
  latest: "最新发售",
  popular: "下载量优先",
  rating: "评分优先",
  price_asc: "价格从低到高",
  price_desc: "价格从高到低",
};
export type Sort = keyof typeof sorts | "similarity";
export const pageSize = 24;
export const rjID = (value: string) => {
  const m = value.trim().match(/^(?:RJ)?(\d{6}|\d{8})$/i);
  return m ? "RJ" + m[1] : "";
};
export const format = (n: number) => n.toLocaleString("zh-CN");
export const price = (work: Work) =>
  work.price === 0 ? "免费" : "¥" + format(work.price);
export const workUrl = (work: Work) =>
  "https://www.dlsite.com/" +
  encodeURIComponent(work.siteId) +
  "/work/=/product_id/" +
  work.index +
  ".html";
export const coverUrl = (id: string) => {
  const n = id.slice(2);
  const folder = String(Math.ceil(Number(n) / 1000) * 1000).padStart(
    n.length,
    "0",
  );
  return (
    "https://img.dlsite.jp/resize/images2/work/doujin/RJ" +
    folder +
    "/" +
    id +
    "_img_main_240x240.jpg"
  );
};

export const useStored = <T>(key: string, fallback: T) => {
  const [value, set] = useState<T>(() => {
    try {
      const stored = localStorage.getItem("dlsf.v1." + key);
      return stored ? (JSON.parse(stored) as T) : fallback;
    } catch {
      return fallback;
    }
  });
  useEffect(() => {
    try {
      localStorage.setItem("dlsf.v1." + key, JSON.stringify(value));
    } catch {
      window.dispatchEvent(new Event("storage-unavailable"));
    }
  }, [key, value]);
  return [value, set] as const;
};

export const matchesRule = (work: Work, rules: Rules) =>
  rules.ids.includes(work.index) ||
  rules.makers.includes(work.maker) ||
  rules.genres.some((id) => work.tags.includes(id)) ||
  rules.keywords.some((word) =>
    [work.name, work.maker].some((field) =>
      field.toLowerCase().includes(word.toLowerCase()),
    ),
  );

export const orderWorks = (items: Work[], sort: Sort) => {
  const compare = {
    latest: (a: Work, b: Work) => b.registDate.localeCompare(a.registDate),
    popular: (a: Work, b: Work) => b.dlCount - a.dlCount,
    rating: (a: Work, b: Work) => b.rate - a.rate,
    price_asc: (a: Work, b: Work) => a.price - b.price,
    price_desc: (a: Work, b: Work) => b.price - a.price,
    similarity: (a: Work, b: Work) => (b.score ?? 0) - (a.score ?? 0),
  };
  return [...items].sort(compare[sort]);
};
