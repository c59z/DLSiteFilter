package initialize

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"dlsitefilter/internal/domain/syncer"
	"dlsitefilter/internal/repository/dlsite"
	"dlsitefilter/internal/repository/locales"
	"dlsitefilter/internal/repository/sqlite"
	usecase "dlsitefilter/internal/usecase/syncer"

	"go.uber.org/zap"
)

// InitSync 为持有副本锁的任务装配采集服务。成功后由调用方关闭写连接。
func InitSync(ctx context.Context, target string, interval time.Duration, workers int, refresh bool, logger *zap.Logger) (*usecase.Service, func() error, error) {
	var err error
	var genres map[string]bool
	if !refresh {
		genres, err = locales.LoadSyncGenres(target)
		if err != nil {
			return nil, nil, err
		}
	}
	writer, err := sqlite.OpenWriter(ctx, target)
	if err != nil {
		return nil, nil, err
	}
	return usecase.NewService(dlsite.NewClient(interval).WithLogger(logger), writer, genres, workers), writer.Close, nil
}

// SyncStatus 优先只读查看同步副本，尚未创建时查看源库。
func SyncStatus(ctx context.Context, source, target string) (syncer.Status, string, error) {
	dir := target
	if _, err := os.Stat(filepath.Join(dir, "works.sqlite")); errors.Is(err, os.ErrNotExist) {
		dir = source
	} else if err != nil {
		return syncer.Status{}, "", err
	}
	repo, err := sqlite.Open(dir)
	if err != nil {
		return syncer.Status{}, "", err
	}
	status, err := repo.SyncStatus(ctx)
	return status, dir, errors.Join(err, repo.Close())
}
