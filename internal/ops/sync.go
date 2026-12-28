package ops

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"dlsitefilter/internal/config"
	"dlsitefilter/internal/core"
	"dlsitefilter/internal/domain/syncer"
	"dlsitefilter/internal/initialize"
	"dlsitefilter/internal/repository/snapshot"
	usecase "dlsitefilter/internal/usecase/syncer"

	"go.uber.org/zap"
)

type syncOptions struct {
	genres, vectors                    bool
	publish, rollback, daily, schedule bool
	genreInput                         string
	request                            usecase.Request
	out                                string
	show                               bool
	interval                           time.Duration
}

func parseSync(args []string, output io.Writer) (syncOptions, error) {
	var opts syncOptions
	flags := flag.NewFlagSet("sync", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.BoolVar(&opts.publish, "publish", false, "补全副本中的标签向量、校验并发布到网站")
	flags.BoolVar(&opts.rollback, "rollback", false, "将网站切换到上一次发布前的数据")
	flags.BoolVar(&opts.daily, "daily", false, "执行一次增量采集、补标签、更新向量并发布")
	flags.BoolVar(&opts.schedule, "schedule", false, "按配置的日本时间每天运行一次 -daily")
	flags.BoolVar(&opts.genres, "genres", false, "采集标签、分类及五语译名，增量更新向量")
	flags.BoolVar(&opts.vectors, "vectors", false, "合并暂存标签，修复缺失或无效的向量，配合 -force 全部重算")
	flags.StringVar(&opts.genreInput, "genre-input", "", "从指定目录读取三分区五语种原始响应，需搭配 -genres")
	flags.StringVar(&opts.out, "out", filepath.Join(".local", "sync"), "同步副本目录，必须与只读数据目录分开")
	flags.BoolVar(&opts.show, "show", false, "只读查看副本进度，首次运行查看源库")
	flags.BoolVar(&opts.request.Update, "update", false, "重试失败日期并增量采集至日本时间昨天")
	flags.StringVar(&opts.request.Date, "date", "", "指定上架日期或范围起点 YYYY-MM-DD")
	flags.StringVar(&opts.request.To, "to", "", "范围终点 YYYY-MM-DD，含当天")
	flags.BoolVar(&opts.request.Force, "force", false, "与 -date 同用时重新采集已完成日期，与 -genres 或 -vectors 同用时重算全部向量")
	flags.BoolVar(&opts.request.Refresh, "refresh", false, "只刷新指定日期内已有作品的价格、在售状态和统计数据")
	flags.IntVar(&opts.request.Limit, "limit", 0, "最多处理的源记录数，0 为不限，限量试跑不推进日期")
	flags.DurationVar(&opts.interval, "interval", 2*time.Second, "请求最短间隔，至少 1s")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() > 0 || strings.TrimSpace(opts.out) == "" || opts.interval < time.Second {
		return opts, errors.New("请检查参数、输出目录和请求间隔，使用 -h 查看帮助")
	}
	if opts.genreInput != "" && !opts.genres {
		return opts, errors.New("-genre-input 需要搭配 -genres")
	}
	modes := 0
	for _, selected := range []bool{opts.genres, opts.vectors, opts.show, opts.publish, opts.rollback, opts.daily, opts.schedule} {
		if selected {
			modes++
		}
	}
	allowed := usecase.Request{Force: (opts.genres || opts.vectors) && opts.request.Force}
	if modes > 1 || (modes == 1 && opts.request != allowed) {
		return opts, errors.New("请单独指定一种同步操作，使用 -h 查看帮助")
	}
	if opts.daily || opts.schedule {
		opts.request.Update = true
	}
	return opts, nil
}

// Sync 运行作品同步命令。缺少采集范围时不会自动发起请求。
func Sync(ctx context.Context, args []string, output io.Writer) (err error) {
	opts, err := parseSync(args, output)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	cfg, err := core.InitConfig()
	if err != nil {
		return err
	}
	if opts.show {
		source, err := snapshot.Resolve(cfg.Database.Directory)
		if err != nil {
			return err
		}
		status, dir, err := initialize.SyncStatus(ctx, source, opts.out)
		if err != nil {
			return err
		}
		printStatus(output, dir, status)
		return nil
	}
	if !opts.rollback {
		if err := snapshot.CheckTarget(cfg.Database.Directory, opts.out); err != nil {
			return err
		}
	}
	logger, closeLogger, err := core.InitSyncLogger(cfg.Zap)
	if err != nil {
		return err
	}
	defer closeLogger()
	job := syncJob{cfg: cfg, opts: opts, output: output, log: logger}
	if opts.schedule {
		return job.schedule(ctx)
	}
	return job.run(ctx)
}

type syncJob struct {
	cfg    config.Config
	opts   syncOptions
	output io.Writer
	log    *zap.Logger
}

func (j syncJob) run(ctx context.Context) (err error) {
	started := time.Now()
	j.log = j.log.With(zap.String("run", started.UTC().Format(time.RFC3339Nano)))
	j.log.Info("同步开始", zap.String("out", j.opts.out), zap.Int("workers", j.cfg.Sync.Workers),
		zap.Bool("daily", j.opts.daily || j.opts.schedule), zap.Bool("update", j.opts.request.Update),
		zap.Bool("publish", j.opts.publish), zap.Bool("rollback", j.opts.rollback),
		zap.Bool("genres", j.opts.genres), zap.Bool("vectors", j.opts.vectors), zap.Bool("refresh", j.opts.request.Refresh), zap.Bool("force", j.opts.request.Force),
		zap.String("date", j.opts.request.Date), zap.String("to", j.opts.request.To), zap.Int("limit", j.opts.request.Limit))
	defer func() {
		elapsed := zap.Duration("seconds", time.Since(started))
		if err != nil {
			j.log.Error("同步未完成", elapsed, zap.Error(err))
		} else {
			j.log.Info("同步完成", elapsed)
		}
	}()
	root := j.cfg.Database.Directory
	if j.opts.rollback {
		dir, err := snapshot.Rollback(ctx, root)
		if err != nil {
			return err
		}
		j.log.Info("网站已回退", zap.String("directory", dir))
		fmt.Fprintln(j.output, "网站已回退到", dir)
		return nil
	}
	source, err := snapshot.Resolve(root)
	if err != nil {
		return err
	}
	if j.opts.genres || j.opts.vectors {
		return syncGenres(ctx, source, j.opts, j.output)
	}
	if j.opts.publish {
		release, err := snapshot.Lock(j.opts.out)
		if err != nil {
			return err
		}
		defer release()
		return j.publish(ctx, false)
	}
	return j.syncWorks(ctx, source, started)
}

func printStatus(output io.Writer, dir string, status syncer.Status) {
	through := status.Through
	if through == "" {
		through = "暂无"
	}
	fmt.Fprintf(output, "%s  共 %d 部作品  连续同步至 %s（日本时间）\n", filepath.Join(dir, "works.sqlite"), status.Total, through)

	if len(status.Failures) > 0 {
		fmt.Fprintf(output, "待重试 %d 项\n", len(status.Failures))
	}
	for _, failure := range status.Failures {
		action := "待补采"
		if failure.Refresh {
			action = "待刷新"
		}
		reason := failure.Reason
		if reason == "" {
			reason = "旧记录无错误详情"
		}
		fmt.Fprintf(output, "%s  %s  %s\n", failure.Day, action, reason)
	}
}
