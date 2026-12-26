package initialize

import (
	searchhttp "dlsitefilter/internal/adapter/httpapi/search"
	"dlsitefilter/internal/usecase/search"

	"go.uber.org/zap"
)

// InitSearch 装配作品发现页面的业务服务和接口。
func InitSearch(repo search.Repository, logger *zap.Logger) RouteRegistrar {
	return searchhttp.NewHandler(search.NewService(repo), logger)
}
