package catalog

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册只读查询接口。
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/info", h.info)
	group.GET("/locale/:locale", h.locale)
	group.GET("/works", h.works)
}
