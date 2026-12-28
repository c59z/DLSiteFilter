package genres

import (
	"context"
	"fmt"
	"math"

	"dlsitefilter/internal/domain/genres"
)

// 以首个分区的作品类型为准，标签则在三个分区间按编号合并。
func (s *Service) collect(ctx context.Context) (genres.Catalog, error) {
	out := genres.Catalog{Genres: make(map[string]genres.Entry)}
	for _, site := range []string{"maniax", "home", "girls-pro"} {
		catalog, err := s.collectSite(ctx, site)
		if err != nil {
			return genres.Catalog{}, fmt.Errorf("采集 %s: %w", site, err)
		}
		if site == "maniax" {
			out.Formats = catalog.Formats
		}
		for id, entry := range catalog.Genres {
			if prior, ok := out.Genres[id]; ok {
				if entry.Count > math.MaxInt-prior.Count {
					return genres.Catalog{}, fmt.Errorf("标签 %s 计数溢出", id)
				}
				if len(prior.Name) >= len(entry.Name) {
					entry, prior = prior, entry
				}
				fillMissing(entry, prior)
				entry.Count += prior.Count
			}
			out.Genres[id] = entry
		}
	}
	return out, nil
}

func (s *Service) collectSite(ctx context.Context, site string) (genres.Catalog, error) {
	base, err := s.source.Genres(ctx, site, "ja_JP")
	if err != nil {
		return genres.Catalog{}, fmt.Errorf("ja_JP: %w", err)
	}
	for _, locale := range []string{"en_US", "zh_CN", "zh_TW", "ko_KR"} {
		if err := ctx.Err(); err != nil {
			return genres.Catalog{}, err
		}
		data, err := s.source.Genres(ctx, site, locale)
		if err != nil {
			return genres.Catalog{}, fmt.Errorf("%s: %w", locale, err)
		}
		translated := addLanguage(base.Genres, data.Genres, locale)
		formatTranslated := addLanguage(base.Formats, data.Formats, locale)
		// 错误的缓存或语言回退可能在每种语言下都返回同一份日文响应。
		if !translated && !formatTranslated {
			return genres.Catalog{}, fmt.Errorf("%s 目录缺少可识别的译名或与日文响应完全一致", locale)
		}
	}
	counts, err := s.source.Counts(ctx, site)
	if err != nil {
		return genres.Catalog{}, fmt.Errorf("作品数量: %w", err)
	}
	matched := false
	for id, entry := range base.Genres {
		count, ok := counts[id]
		if count < 0 {
			return genres.Catalog{}, fmt.Errorf("标签 %s 计数无效", id)
		}
		matched = matched || ok
		entry.Count = count
		base.Genres[id] = entry
	}
	if !matched {
		return genres.Catalog{}, fmt.Errorf("统计页面与日文标签没有相同编号")
	}
	return base, nil
}

func addLanguage(base, localized map[string]genres.Entry, locale string) bool {
	different := false
	for id, entry := range localized {
		target, ok := base[id]
		if !ok {
			continue
		}
		name, category := entry.Name[locale], entry.Category[locale]
		if name == "" || category == "" {
			continue
		}
		if name != target.Name["ja_JP"] || category != target.Category["ja_JP"] {
			different = true
		}
		target.Name[locale] = name
		target.Category[locale] = category
	}
	return different
}

func fillMissing(dst, src genres.Entry) {
	for locale, name := range src.Name {
		if dst.Name[locale] == "" && name != "" && src.Category[locale] != "" {
			dst.Name[locale] = name
			dst.Category[locale] = src.Category[locale]
		}
	}
}
