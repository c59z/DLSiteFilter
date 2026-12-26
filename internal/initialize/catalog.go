package initialize

import (
	cataloghttp "dlsitefilter/internal/adapter/httpapi/catalog"
	"dlsitefilter/internal/config"
	"dlsitefilter/internal/repository/locales"
	"dlsitefilter/internal/usecase/catalog"

	"go.uber.org/zap"
)

// InitCatalog 加载翻译表，组装查询用例和 HTTP 处理器。
func InitCatalog(settings config.Database, repo catalog.Repository, logger *zap.Logger) (RouteRegistrar, error) {
	translations, err := locales.Load(settings.Directory)
	if err != nil {
		return nil, err
	}

	service := catalog.NewService(repo, translations)
	return cataloghttp.NewHandler(service, logger), nil
}
