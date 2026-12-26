package search

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册作品发现页的查询接口。
func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	group.POST("/search", h.search)
}
