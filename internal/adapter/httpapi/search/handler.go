package search

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"dlsitefilter/internal/domain/search"
	"dlsitefilter/internal/logging"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Service 提供作品发现页面的检索能力。
type Service interface {
	Search(context.Context, search.Query) (search.Result, error)
}

// Handler 处理分页、筛选与排序请求。
type Handler struct {
	service Service
	logger  *zap.Logger
}

// NewHandler 创建作品发现处理器。
func NewHandler(service Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) search(c *gin.Context) {
	query := search.Query{Page: 1, PageSize: 24, Sort: "popular", Ages: "000"}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 512<<10))
	if err := decoder.Decode(&query); err != nil || decoder.Decode(new(any)) != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"state": "error", "message": "Invalid request."})
		return
	}
	if err := query.Validate(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"state": "error", "message": "Invalid " + err.Error() + "."})
		return
	}

	ctx := c.Request.Context()
	result, err := h.service.Search(ctx, query)
	if err != nil {
		logging.FromContext(ctx, h.logger).Error("search works", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"state": "error", "message": "Database query failed."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"state":  "success",
		"result": result.Works,
		"info":   gin.H{"length": result.Total},
	})
}
