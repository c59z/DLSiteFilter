package syncer

import (
	"context"
	"fmt"
	"sync"

	"dlsitefilter/internal/domain/syncer"
)

type dayJob struct {
	day   string
	limit int
}

type dayResult struct {
	day  string
	rows []syncer.Record
	err  error
}

func (s *Service) fetchDays(ctx context.Context, jobs <-chan dayJob, results chan<- dayResult) {
	for job := range jobs {
		rows, err := s.source.Day(ctx, job.day, job.limit)
		if job.limit > 0 && len(rows) > job.limit {
			rows = rows[:job.limit]
		}
		select {
		case results <- dayResult{day: job.day, rows: rows, err: err}:
		case <-ctx.Done():
			return
		}
	}
}

// Run 并发请求日期，按返回顺序串行提交。单日失败不影响其余日期，最终汇总返回错误。
func (s *Service) Run(ctx context.Context, p Plan, report func(Report)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.Empty() {
		return nil
	}
	days, err := s.pendingDays(ctx, p)
	if err != nil || len(days) == 0 {
		return err
	}

	workers := min(s.workers, len(days))
	if workers < 1 {
		return fmt.Errorf("sync workers must be positive")
	}
	// 限量试跑按日期消耗同一份额度，不预取超出限额的下一天。
	if p.limit > 0 {
		workers = 1
	}
	ctx, cancel := context.WithCancel(ctx)
	jobs := make(chan dayJob)
	results := make(chan dayResult)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.fetchDays(ctx, jobs, results)
		}()
	}
	defer func() {
		cancel()
		close(jobs)
		wg.Wait()
	}()

	remaining := p.limit
	pending, failed := 0, 0
	for len(days) > 0 || pending > 0 {
		var send chan<- dayJob
		var job dayJob
		if len(days) > 0 {
			send = jobs
			job = dayJob{day: days[0], limit: remaining}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case send <- job:
			days = days[1:]
			pending++
		case result := <-results:
			pending--
			r, err := s.commit(ctx, p, result)
			if err != nil {
				return err
			}
			report(r)
			if r.Err != nil {
				failed++
			}
			if p.limit > 0 {
				remaining -= r.Read
				if remaining == 0 {
					days = nil
				}
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d 个日期同步失败", failed)
	}
	return nil
}
