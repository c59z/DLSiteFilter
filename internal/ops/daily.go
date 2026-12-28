package ops

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

var japanTime = time.FixedZone("JST", 9*60*60)

func nextSyncTime(now, clock time.Time) time.Time {
	year, month, day := now.In(japanTime).Date()
	next := time.Date(year, month, day, clock.Hour(), clock.Minute(), 0, 0, japanTime)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// 顺序等待和执行，同一次采集即使跨日也不会重入。
func (j syncJob) schedule(ctx context.Context) error {
	clock, err := time.Parse("15:04", j.cfg.Sync.Time)
	if err != nil {
		return err
	}
	for ctx.Err() == nil {
		next := nextSyncTime(time.Now(), clock)
		j.log.Info("等待每日同步", zap.String("next", next.Format(time.RFC3339)))
		fmt.Fprintln(j.output, "下次同步", next.Format(time.RFC3339))
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
			if err := j.run(ctx); err != nil && ctx.Err() == nil {
				fmt.Fprintf(j.output, "每日同步失败，保留网站当前版本，下次继续补采。%v\n", err)
			}
		}
	}
	return nil
}
