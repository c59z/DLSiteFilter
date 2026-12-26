package app

import (
	"dlsitefilter/internal/core"
	"dlsitefilter/internal/initialize"
)

// Run 按依赖顺序初始化各模块，并在退出时逆序释放资源。
func Run() error {
	settings, err := core.InitConfig()
	if err != nil {
		return err
	}

	logger, closeLogger, err := core.InitLogger(settings.Zap)
	if err != nil {
		return err
	}
	defer closeLogger()

	database, closeDatabase, err := initialize.InitDatabase(settings.Database, logger)
	if err != nil {
		return err
	}
	defer closeDatabase()

	catalog, err := initialize.InitCatalog(settings.Database, database, logger)
	if err != nil {
		return err
	}

	similarity, err := initialize.InitSimilarity(settings.Database, database, logger)
	if err != nil {
		return err
	}

	search := initialize.InitSearch(database, logger)
	router := initialize.InitRouter(logger, catalog, similarity, search)
	return core.RunServer(settings.Server.Address, router, logger)
}
