package initialize

import (
	"time"

	"dlsitefilter/internal/adapter/httpapi"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RouteRegistrar 在 API 前缀下注册模块路由。
type RouteRegistrar interface {
	RegisterRoutes(*gin.RouterGroup)
}

// InitRouter 装配通用中间件、网页与查询接口。
func InitRouter(logger *zap.Logger, modules ...RouteRegistrar) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	_ = router.SetTrustedProxies(nil)
	router.Use(
		httpapi.RequestID(logger),
		httpapi.AccessLog(logger),
		httpapi.Recovery(logger),
		httpapi.Timeout(10*time.Second),
	)
	router.StaticFile("/", "web/dist/index.html")
	router.Static("/static", "web/dist/static")
	for _, module := range modules {
		module.RegisterRoutes(router.Group("/api"))
	}
	return router
}
