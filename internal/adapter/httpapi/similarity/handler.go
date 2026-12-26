package similarity

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"dlsitefilter/internal/domain/similarity"
	"dlsitefilter/internal/logging"
	search "dlsitefilter/internal/usecase/similarity"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Service 按筛选条件返回相似作品和候选总数。
type Service interface {
	Search(context.Context, similarity.Query) (similarity.Result, error)
}

// Handler 处理相似作品查询。
type Handler struct {
	service Service
	logger  *zap.Logger
}

// NewHandler 创建相似作品处理器。
func NewHandler(service Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// RegisterRoutes 注册相似度查询接口。
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/similarity", h.search)
}

func invalidRequest(c *gin.Context, field string) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{"detail": []gin.H{{
		"type": "value_error", "loc": []string{"body", field}, "msg": "Invalid " + field,
	}}})
}

func (h *Handler) search(c *gin.Context) {
	request := defaultRequest()
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 512<<10))
	if err := decoder.Decode(&request); err != nil {
		invalidRequest(c, "request")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		invalidRequest(c, "request")
		return
	}
	query, field := request.query()
	if field != "" {
		invalidRequest(c, field)
		return
	}

	start := time.Now()
	ctx := c.Request.Context()
	result, err := h.service.Search(ctx, query)
	if err != nil {
		var problem search.QueryError
		if errors.As(err, &problem) {
			c.JSON(http.StatusOK, gin.H{"state": "error", "message": problem.Error()})
			return
		}
		logging.FromContext(ctx, h.logger).Error("search similar works", zap.Error(err))
		c.JSON(http.StatusOK, gin.H{"state": "error", "message": "Database query failed."})
		return
	}

	// 页面按下标读取作品编号和相似度，并按页批量加载详情。
	matches := make([][2]any, len(result.Matches))
	for i, item := range result.Matches {
		matches[i] = [2]any{item.ID, item.Score}
	}
	c.JSON(http.StatusOK, gin.H{
		"state":  "success",
		"result": matches,
		"info":   gin.H{"length": result.Count, "time": time.Since(start).Seconds()},
	})
}
