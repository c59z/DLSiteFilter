package initialize

import (
	"net/http"

	"dlsitefilter/internal/adapter/httpapi"
	"dlsitefilter/internal/config"
	"dlsitefilter/internal/core"
	"dlsitefilter/internal/repository/snapshot"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// InitWebsite 打开当前发布版本，随后监听发布和回退操作。
func InitWebsite(settings config.Database, limits config.Limits, logger *zap.Logger) (http.Handler, func(), error) {
	// 跨数据库版本共用计数，旧请求退出前仍占用计算名额。
	guard := httpapi.NewRateLimit(limits)
	slots := make(chan struct{}, limits.SimilarityConcurrency)
	resolve := func() (string, error) {
		return snapshot.Resolve(settings.Directory)
	}
	open := func(dir string) (http.Handler, func(), error) {
		version := settings
		version.Directory = dir
		return openWebsite(version, logger, guard, slots)
	}
	return core.WatchSnapshots(resolve, open, logger)
}

// 所有查询模块使用同一版本的数据库、翻译表和向量空间。
func openWebsite(settings config.Database, logger *zap.Logger, guard gin.HandlerFunc, slots chan struct{}) (http.Handler, func(), error) {
	database, closeDatabase, err := InitDatabase(settings, logger)
	if err != nil {
		return nil, nil, err
	}
	catalog, err := InitCatalog(settings, database, logger)
	if err != nil {
		closeDatabase()
		return nil, nil, err
	}
	similarity, err := InitSimilarity(settings, database, logger, slots)
	if err != nil {
		closeDatabase()
		return nil, nil, err
	}
	search := InitSearch(database, logger)
	return InitRouter(logger, guard, catalog, similarity, search), closeDatabase, nil
}
