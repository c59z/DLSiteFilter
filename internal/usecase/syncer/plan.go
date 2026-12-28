package syncer

import (
	"errors"
	"fmt"
	"time"

	"dlsitefilter/internal/domain/syncer"
)

var japan = time.FixedZone("JST", 9*60*60)

// Request 指定采集日期或自动增量模式。Limit 限制整个任务处理的源记录数。
type Request struct {
	Date, To               string
	Update, Refresh, Force bool
	Limit                  int
}

// Plan 保存已校验的日本日期范围，起止日均包含在内。
type Plan struct {
	start, end, today time.Time
	limit             int
	refresh, force    bool
	retry             []string
}

// Empty 表示已有进度已覆盖到昨天，无需拉取新目录。
func (p Plan) Empty() bool {
	return p.start.After(p.end) && len(p.retry) == 0
}

// Plan 根据连续完成的日期制定增量计划。当天可能仍有新作，只允许手动采集。
func (r Request) Plan(through string, now time.Time) (Plan, error) {
	if r.Limit < 0 {
		return Plan{}, errors.New("limit must be non-negative")
	}
	if r.Force && (r.Refresh || r.Update) {
		return Plan{}, errors.New("-force requires -date and cannot be combined with -refresh or -update")
	}
	year, month, day := now.In(japan).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, japan)
	plan := Plan{today: today, limit: r.Limit, refresh: r.Refresh, force: r.Force}
	if r.Update {
		if r.Date != "" || r.To != "" || r.Refresh {
			return Plan{}, errors.New("-update cannot be combined with -date, -to or -refresh")
		}
		if through == "" {
			return Plan{}, errors.New("no completed days yet, use -date to select a starting date")
		}
		last, err := time.ParseInLocation(time.DateOnly, through, japan)
		if err != nil {
			return Plan{}, fmt.Errorf("invalid sync progress: %w", err)
		}
		plan.start, plan.end = last.AddDate(0, 0, 1), today.AddDate(0, 0, -1)
		return plan, nil
	}
	if r.Date == "" {
		return Plan{}, errors.New("choose -date YYYY-MM-DD, -update or -show")
	}
	if r.To == "" {
		r.To = r.Date
	}
	start, err := time.ParseInLocation(time.DateOnly, r.Date, japan)
	if err != nil {
		return Plan{}, fmt.Errorf("invalid -date: %w", err)
	}
	end, err := time.ParseInLocation(time.DateOnly, r.To, japan)
	if err != nil {
		return Plan{}, fmt.Errorf("invalid -to: %w", err)
	}
	if start.Year() < 2000 || end.Before(start) || end.After(today) {
		return Plan{}, fmt.Errorf("expected 2000-01-01 <= -date <= -to <= %s (JST)", today.Format(time.DateOnly))
	}
	plan.start, plan.end = start, end
	return plan, nil
}

// PlanForStatus 将历史强制重采失败的日期补回增量计划，不重复获取它与正常起点之间的日期。
func (r Request) PlanForStatus(status syncer.Status, now time.Time) (Plan, error) {
	plan, err := r.Plan(status.Through, now)
	if err != nil || !r.Update {
		return plan, err
	}
	for _, failure := range status.Failures {
		if failure.Refresh || failure.Day > status.Through {
			continue
		}
		date, err := time.ParseInLocation(time.DateOnly, failure.Day, japan)
		if err != nil {
			return Plan{}, fmt.Errorf("无效的待补采日期: %w", err)
		}
		if date.Before(plan.today) {
			plan.retry = append(plan.retry, failure.Day)
		}
	}
	return plan, nil
}
