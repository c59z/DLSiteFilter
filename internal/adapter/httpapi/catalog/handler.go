package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"dlsitefilter/internal/domain/catalog"
	"dlsitefilter/internal/logging"
	query "dlsitefilter/internal/usecase/catalog"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Service 约定 HTTP 层需要的目录查询能力。
type Service interface {
	Info(context.Context) (catalog.Info, error)
	Locale(string) catalog.Locale
	Works(context.Context, []string) ([]catalog.Work, error)
}

// Handler 负责查询参数和 JSON 协议之间的转换。
type Handler struct {
	service Service
	logger  *zap.Logger
}

// NewHandler 创建目录查询处理器。
func NewHandler(service Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) info(c *gin.Context) {
	info, err := h.service.Info(c.Request.Context())
	if err != nil {
		h.queryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"state":  "success",
		"length": info.Length,
		"time":   info.ModifiedAt.UTC().Format(time.DateTime),
	})
}

func (h *Handler) locale(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"state":  "success",
		"locale": h.service.Locale(c.Param("locale")),
	})
}

func (h *Handler) works(c *gin.Context) {
	// 获取查询的RJ号
	ids := c.QueryArray("rj_id")
	if issues := validateIDs(ids); len(issues) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"detail": issues})
		return
	}
	rows, err := h.service.Works(c.Request.Context(), ids)
	if errors.Is(err, query.ErrTooManyWorks) {
		c.JSON(http.StatusOK, gin.H{
			"state":   "error",
			"message": fmt.Sprintf("The maximum number of requesting works is %d.", query.MaxBatchSize),
		})
		return
	}
	if err != nil {
		h.queryError(c, err)
		return
	}

	// 前端用空对象识别未收录编号，不能省略键或返回 null。
	works := make(map[string]any, len(ids))
	for _, id := range ids {
		works[id] = struct{}{}
	}
	for _, row := range rows {
		works[row.ID] = row
	}
	c.JSON(http.StatusOK, gin.H{"state": "success", "works": works})
}

func (h *Handler) queryError(c *gin.Context, err error) {
	logging.FromContext(c.Request.Context(), h.logger).Error("catalog query failed", zap.Error(err))
	c.JSON(http.StatusOK, gin.H{"state": "error", "message": "Database query failed."})
}
