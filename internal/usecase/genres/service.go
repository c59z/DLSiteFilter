// Package genres 合并多语言目录，按日文名称增量更新向量。
package genres

import (
	"context"
	"fmt"
	"maps"
	"reflect"

	"dlsitefilter/internal/domain/genres"
)

// Source 分别读取一个分区的本地化目录和标签作品数量。
type Source interface {
	Genres(ctx context.Context, site, locale string) (genres.Catalog, error)
	Counts(ctx context.Context, site string) (map[string]int, error)
}

// Store 负责同一副本的目录、作品类型和向量。
type Store interface {
	Load(context.Context) (genres.Snapshot, error)
	Save(context.Context, genres.Snapshot) error
}

// Encoder 按输入顺序返回日文文本向量。
type Encoder interface {
	Encode(context.Context, []string) ([][]float64, error)
}

// Service 仅持有一次同步所需的依赖。
type Service struct {
	source  Source
	store   Store
	encoder Encoder
}

// NewService 创建独立的标签同步任务。
func NewService(source Source, store Store, encoder Encoder) *Service {
	return &Service{source: source, store: store, encoder: encoder}
}

// Report 汇总本次更新的标签、分类和向量数量。
type Report struct {
	Genres, Formats, Added, Renamed, Computed int
	Saved                                     bool
}

// Run 先准备完整的数据再保存。仅更新向量时不请求站点。
func (s *Service) Run(ctx context.Context, vectorsOnly, force bool) (Report, error) {
	return s.Sync(ctx, Options{Catalog: !vectorsOnly, Force: force})
}

// Options 指定本次是否采集官方目录、强制重算或按需补全作品标签。
type Options struct {
	Catalog, Force bool
	Discovered     map[string]string
	// 自动任务按需查询官方译名。目录不可用时仍可使用作品中的日文原名。
	OnCatalogError    func(error)
	RetryTranslations bool
}

// Sync 在同一份快照内合并官方目录、作品标签及对应向量。
func (s *Service) Sync(ctx context.Context, opts Options) (Report, error) {
	old, err := s.store.Load(ctx)
	if err != nil {
		return Report{}, err
	}
	next := genres.Snapshot{Catalog: old.Catalog}
	next.Genres = maps.Clone(old.Genres)
	if opts.Catalog || (opts.OnCatalogError != nil && needsCatalog(old.Genres, opts)) {
		fresh, err := s.collect(ctx)
		switch {
		case err == nil:
			next.Genres = keepHistory(old.Genres, fresh.Genres)
			next.Formats = keepHistory(old.Formats, fresh.Formats)
		case opts.Catalog || ctx.Err() != nil:
			return Report{}, err
		default:
			opts.OnCatalogError(err)
		}
	}
	for id, label := range opts.Discovered {
		if _, exists := next.Genres[id]; !exists {
			next.Genres[id] = genres.Entry{
				Category: map[string]string{"ja_JP": "未分類"},
				Name:     map[string]string{"ja_JP": label},
			}
		}
	}
	if len(next.Genres) == 0 || len(next.Formats) == 0 {
		return Report{}, fmt.Errorf("标签或作品类型目录为空，请先执行 -genres")
	}
	report := Report{Genres: len(next.Genres), Formats: len(next.Formats)}
	for id, entry := range next.Genres {
		prior, exists := old.Genres[id]
		if !exists {
			report.Added++
		} else if prior.Name["ja_JP"] != entry.Name["ja_JP"] {
			report.Renamed++
		}
	}
	next.Vectors, report.Computed, err = s.vectors(ctx, old, next.Genres, opts.Force)
	if err != nil {
		return Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if !opts.Force && report.Computed == 0 && reflect.DeepEqual(old, next) {
		return report, nil
	}
	if err := s.store.Save(ctx, next); err != nil {
		return Report{}, fmt.Errorf("保存标签快照: %w", err)
	}
	report.Saved = true
	return report, nil
}

// 保留已下架标签，旧作品仍可能引用它们。日文名称不变时补回本次缺少的译名。
func keepHistory(old, fresh map[string]genres.Entry) map[string]genres.Entry {
	result := maps.Clone(fresh)
	for id, entry := range old {
		current, ok := result[id]
		if !ok {
			result[id] = entry
		} else if current.Name["ja_JP"] == entry.Name["ja_JP"] {
			fillMissing(current, entry)
		}
	}
	return result
}

func needsCatalog(entries map[string]genres.Entry, opts Options) bool {
	for id := range opts.Discovered {
		entry, ok := entries[id]
		if !ok || (opts.RetryTranslations && len(entry.Name) < 5) {
			return true
		}
	}
	return false
}
