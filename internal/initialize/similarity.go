package initialize

import (
	similarityhttp "dlsitefilter/internal/adapter/httpapi/similarity"
	"dlsitefilter/internal/config"
	"dlsitefilter/internal/repository/locales"
	"dlsitefilter/internal/usecase/similarity"

	"go.uber.org/zap"
)

// InitSimilarity 初始化向量空间和相似作品查询模块。
func InitSimilarity(settings config.Database, repo similarity.Repository, logger *zap.Logger, slots chan struct{}) (RouteRegistrar, error) {
	space, formats, err := locales.LoadSpace(settings.Directory)
	if err != nil {
		return nil, err
	}
	service := similarity.NewService(repo, space, formats)
	return similarityhttp.NewHandler(service, logger, slots), nil
}
