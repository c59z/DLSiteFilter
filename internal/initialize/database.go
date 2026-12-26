package initialize

import (
	"context"
	"fmt"
	"time"

	"dlsitefilter/internal/config"
	"dlsitefilter/internal/repository/sqlite"

	"go.uber.org/zap"
)

// InitDatabase 打开只读作品库并验证快照，失败时由本函数回收连接。
func InitDatabase(settings config.Database, logger *zap.Logger) (*sqlite.Repository, func(), error) {
	repo, err := sqlite.Open(settings.Directory)
	if err != nil {
		return nil, nil, err
	}

	closeDatabase := func() {
		if err := repo.Close(); err != nil {
			logger.Error("close catalog", zap.Error(err))
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	info, err := repo.Info(ctx)
	if err != nil {
		closeDatabase()
		return nil, nil, fmt.Errorf("verify catalog: %w", err)
	}
	logger.Info("catalog loaded", zap.Int64("works", info.Length))
	return repo, closeDatabase, nil
}
