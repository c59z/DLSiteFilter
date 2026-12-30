package initialize

import (
	"sync"
	"time"

	"dlsitefilter/internal/adapter/httpapi"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Gin 模式是进程级设置，构建新版路由时不再写入全局状态。
var initGinMode = sync.OnceFunc(func() { gin.SetMode(gin.ReleaseMode) })

// RouteRegistrar 在 API 前缀下注册模块路由。
type RouteRegistrar interface {
	RegisterRoutes(*gin.RouterGroup)
}

// InitRouter 装配通用中间件、网页与查询接口。
func InitRouter(logger *zap.Logger, guard gin.HandlerFunc, modules ...RouteRegistrar) *gin.Engine {
	initGinMode()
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
	api := router.Group("/api", guard)
	for _, module := range modules {
		module.RegisterRoutes(api)
	}
	return router
}
