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

	website, closeWebsite, err := initialize.InitWebsite(settings.Database, settings.Server.Limits, logger)
	if err != nil {
		return err
	}
	defer closeWebsite()

	return core.RunServer(settings.Server.Address, website, logger)
}
