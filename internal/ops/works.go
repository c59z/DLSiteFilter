package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"dlsitefilter/internal/domain/syncer"
	"dlsitefilter/internal/initialize"
	"dlsitefilter/internal/repository/snapshot"
	"dlsitefilter/internal/usecase/genres"
	usecase "dlsitefilter/internal/usecase/syncer"

	"go.uber.org/zap"
)

func (j syncJob) syncWorks(ctx context.Context, source string, now time.Time) error {
	opts := j.opts
	automatic := opts.daily || opts.schedule
	var status syncer.Status
	if opts.request.Update {
		var err error
		status, _, err = initialize.SyncStatus(ctx, source, opts.out)
		if err != nil {
			return err
		}
	}
	plan, err := opts.request.PlanForStatus(status, now)
	if err != nil {
		return err
	}
	prepare := snapshot.Prepare
	if plan.Empty() {
		fmt.Fprintln(j.output, "已同步至昨天，无需采集。")
		if !automatic {
			return nil
		}
		// 上一次可能在写完作品后被中断，仍要恢复标签并完成发布。
		prepare = snapshot.PrepareGenres
	}
	release, err := prepare(ctx, source, opts.out)
	if err != nil {
		return err
	}
	defer release()
	if !plan.Empty() {
		if err := j.collectWorks(ctx, plan); err != nil {
			return err
		}
	}
	if automatic {
		return j.publish(ctx, true)
	}
	return nil
}

func (j syncJob) collectWorks(ctx context.Context, plan usecase.Plan) (err error) {
	opts := j.opts
	service, closeSync, err := initialize.InitSync(ctx, opts.out, opts.interval, j.cfg.Sync.Workers, opts.request.Refresh, j.log)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeSync()) }()
	var succeeded, failed int
	runErr := service.Run(ctx, plan, func(r usecase.Report) {
		j.reportDay(r)
		if r.Err != nil {
			failed++
		} else {
			succeeded++
		}
	})
	j.log.Info("作品同步汇总", zap.Int("succeeded", succeeded), zap.Int("failed", failed))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fmt.Fprintf(j.output, "本次成功 %d 天，失败 %d 天\n", succeeded, failed)
	status, statusErr := service.Status(ctx)
	if statusErr == nil {
		printStatus(j.output, opts.out, status)
		j.log.Info("同步进度", zap.Int64("total", status.Total), zap.String("through", status.Through), zap.Int("pending", len(status.Failures)))
	}
	return errors.Join(runErr, statusErr)
}

func (j syncJob) reportDay(r usecase.Report) {
	log := j.log.With(zap.String("day", r.Day), zap.Bool("refresh", j.opts.request.Refresh), zap.Int("read", r.Read))
	if r.Err != nil {
		log.Error("当日同步失败", zap.Error(r.Err))
		fmt.Fprintf(j.output, "%s  失败  %v\n", r.Day, r.Err)
		return
	}
	log.Info("当日同步完成", zap.Int("inserted", r.Inserted), zap.Int("updated", r.Updated), zap.Int("skipped", r.Skipped),
		zap.Strings("new_tags", r.UnknownTags), zap.Strings("missing_vectors", r.MissingVectors))
	fmt.Fprintf(j.output, "%s  读取 %d  新增 %d  更新 %d  跳过 %d\n", r.Day, r.Read, r.Inserted, r.Updated, r.Skipped)
	if len(r.UnknownTags) > 0 {
		fmt.Fprintln(j.output, "作品提供的新标签已暂存，发布时补齐", strings.Join(r.UnknownTags, ", "))
	}
	if len(r.MissingVectors) > 0 {
		fmt.Fprintln(j.output, "发布时补齐向量", strings.Join(r.MissingVectors, ", "))
	}
}

// 调用时写库连接已关闭，副本锁仍由当前任务持有。
func (j syncJob) publish(ctx context.Context, automatic bool) error {
	dir := j.opts.out
	status, _, err := initialize.SyncStatus(ctx, dir, dir)
	if err != nil {
		return err
	}
	var missing int
	for _, f := range status.Failures {
		if !f.Refresh {
			missing++
		}
	}
	if missing > 0 {
		if automatic {
			return fmt.Errorf("还有 %d 天采集失败，暂不发布", missing)
		}
		fmt.Fprintf(j.output, "注意：还有 %d 天待补采，本次手动发布现有数据。\n", missing)
		j.log.Warn("手动发布含缺口的副本", zap.Int("missing", missing))
	}
	tags, err := initialize.DiscoveredTags(ctx, dir)
	if err != nil {
		return err
	}
	options := genres.Options{Discovered: tags}
	if automatic {
		// 已从作品补录的标签可能稍后才出现在官方译名表中。
		options.RetryTranslations = time.Now().In(japanTime).Weekday() == time.Sunday
		options.OnCatalogError = func(err error) {
			j.log.Warn("官方目录不可用，保留已有译名并使用作品日文标签", zap.Error(err))
			fmt.Fprintln(j.output, "官方目录不可用，新标签沿用作品日文名。", err)
		}
	}
	service := initialize.InitGenreService(dir, "", j.opts.interval)
	result, err := service.Sync(ctx, options)
	if err != nil {
		return fmt.Errorf("补全标签与向量: %w", err)
	}
	j.log.Info("标签与向量已就绪", zap.Int("genres", result.Genres), zap.Int("added", result.Added), zap.Int("computed", result.Computed))
	fmt.Fprintf(j.output, "标签 %d  新增 %d  计算向量 %d  复用向量 %d\n", result.Genres, result.Added, result.Computed, result.Genres-result.Computed)
	version, err := snapshot.Publish(ctx, dir, j.cfg.Database.Directory)
	if err != nil {
		return err
	}
	j.log.Info("网站数据已发布", zap.String("directory", version), zap.Int64("total", status.Total))
	fmt.Fprintf(j.output, "已发布 %d 部作品到 %s\n", status.Total, version)
	return nil
}
