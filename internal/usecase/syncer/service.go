// Package syncer 组织逐日采集、标签筛选和进度提交。
package syncer

import (
	"context"
	"fmt"
	"slices"
	"time"

	"dlsitefilter/internal/domain/syncer"
)

// Source 支持按上架日期并发获取作品，单个日期由同一次调用负责重试。
type Source interface {
	Day(ctx context.Context, day string, limit int) ([]syncer.Record, error)
}

// Store 在一个事务内写入当天作品并按需登记进度。
type Store interface {
	SetBaseline(ctx context.Context, day string) error
	CompletedDays(ctx context.Context, start, end string) (map[string]bool, error)
	RecordFailure(ctx context.Context, failure syncer.Failure) error
	SaveDay(ctx context.Context, day string, records []syncer.Record, complete, refresh bool) (syncer.Changes, error)
	Status(context.Context) (syncer.Status, error)
}

// Report 记录单日采集结果。缺失标签和缺失向量按编号分别报告。
type Report struct {
	Day  string
	Read int
	Err  error
	syncer.Changes
	UnknownTags, MissingVectors []string
}

// Service 持有一次同步所需的目录、写入仓储和标签快照。
type Service struct {
	source  Source
	store   Store
	genres  map[string]bool
	workers int
}

// NewService 创建并发读取、串行提交的采集服务。
func NewService(source Source, store Store, genres map[string]bool, workers int) *Service {
	return &Service{source: source, store: store, genres: genres, workers: workers}
}

// Status 返回已写入的作品数量和连续完成的日期。
func (s *Service) Status(ctx context.Context) (syncer.Status, error) {
	return s.store.Status(ctx)
}

// pendingDays 在分发日期前过滤已完成记录，刷新和明确指定重采时除外。
func (s *Service) pendingDays(ctx context.Context, p Plan) ([]string, error) {
	var done map[string]bool
	if !p.refresh && !p.force {
		var err error
		done, err = s.store.CompletedDays(ctx, p.start.Format(time.DateOnly), p.end.Format(time.DateOnly))
		if err != nil {
			return nil, fmt.Errorf("get completed dates: %w", err)
		}
	}
	if !p.refresh && p.limit == 0 && p.start.Before(p.today) {
		// 以开始日期的前一天为初始基准。即使首日失败，后续成功也不会越过缺口。
		if err := s.store.SetBaseline(ctx, p.start.AddDate(0, 0, -1).Format(time.DateOnly)); err != nil {
			return nil, fmt.Errorf("set sync baseline: %w", err)
		}
	}
	days := slices.Clone(p.retry)
	for date := p.start; !date.After(p.end); date = date.AddDate(0, 0, 1) {
		day := date.Format(time.DateOnly)
		if !done[day] {
			days = append(days, day)
		}
	}
	return days, nil
}

// commit 只在调度协程中执行。写入失败时当天事务已回滚，失败日期单独记录。
func (s *Service) commit(ctx context.Context, p Plan, result dayResult) (Report, error) {
	r := Report{Day: result.day, Read: len(result.rows), Err: result.err}
	complete := p.limit == 0 && (p.refresh || result.day < p.today.Format(time.DateOnly))
	if r.Err == nil {
		records := s.filter(result.rows, p.refresh, &r)
		if r.Err == nil {
			r.Changes, r.Err = s.store.SaveDay(ctx, r.Day, records, complete, p.refresh)
		}
		r.Skipped += r.Read - len(records)
	}
	if err := ctx.Err(); err != nil {
		return r, err
	}
	if r.Err != nil && complete {
		if err := s.store.RecordFailure(ctx, syncer.Failure{Day: r.Day, Refresh: p.refresh, Reason: r.Err.Error()}); err != nil {
			return r, fmt.Errorf("record failure for %s: %w (original error: %v)", r.Day, err, r.Err)
		}
	}
	return r, nil
}

// 新标签随作品一起提交，避免补向量失败后只能重采整天。刷新统计不改动标签。
func (s *Service) filter(rows []syncer.Record, refresh bool, report *Report) []syncer.Record {
	seen := make(map[string]bool, len(rows))
	records := make([]syncer.Record, 0, len(rows))
	for _, row := range rows {
		if seen[row.ID] {
			continue
		}
		if !refresh {
			tags := make([]string, 0, len(row.Tags))
			var discovered map[string]string
			for _, id := range row.Tags {
				available, known := s.genres[id]
				switch {
				case !known:
					report.UnknownTags = append(report.UnknownTags, id)
					if row.TagNames[id] == "" {
						report.Err = fmt.Errorf("作品 %s 的新标签 %s 缺少名称", row.ID, id)
						return nil
					}
					if discovered == nil {
						discovered = make(map[string]string)
					}
					discovered[id] = row.TagNames[id]
				case !available:
					report.MissingVectors = append(report.MissingVectors, id)
				}
				if !slices.Contains(tags, id) {
					tags = append(tags, id)
				}
			}
			if len(tags) == 0 {
				continue
			}
			row.Tags, row.TagNames = tags, discovered
		}
		seen[row.ID] = true
		records = append(records, row)
	}
	slices.Sort(report.UnknownTags)
	report.UnknownTags = slices.Compact(report.UnknownTags)
	slices.Sort(report.MissingVectors)
	report.MissingVectors = slices.Compact(report.MissingVectors)
	return records
}
