package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"dlsitefilter/internal/logging"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestIDHeader 用于关联客户端请求和服务日志。
const RequestIDHeader = "X-Request-ID"

func validRequestID(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for _, char := range []byte(value) {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '.' || char == '_' || char == '-') {
			return false
		}
	}
	return true
}

// RequestID 只沿用单个合法标识，其他情况生成新标识。
func RequestID(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		values := c.Request.Header.Values(RequestIDHeader)
		var id string
		if len(values) == 1 && validRequestID(values[0]) {
			id = values[0]
		} else {
			var random [16]byte
			if _, err := rand.Read(random[:]); err != nil {
				base.Error("generate request id", zap.Error(err))
				c.AbortWithStatus(http.StatusInternalServerError)
				return
			}
			id = hex.EncodeToString(random[:])
		}
		c.Header(RequestIDHeader, id)
		c.Request = c.Request.WithContext(logging.WithRequest(c.Request.Context(), base, id))
		c.Next()
	}
}

// AccessLog 记录路由模板，避免写入查询参数。
func AccessLog(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		logging.FromContext(c.Request.Context(), base).Info("http request",
			zap.String("method", c.Request.Method),
			zap.String("route", c.FullPath()),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", time.Since(start)),
		)
	}
}

// Recovery 记录异常堆栈，不向客户端暴露内部错误。
func Recovery(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logging.FromContext(c.Request.Context(), base).Error("request panic",
					zap.String("panic_type", fmt.Sprintf("%T", recovered)),
					zap.ByteString("stack", debug.Stack()),
				)
				c.Abort()
				if !c.Writer.Written() {
					c.JSON(http.StatusInternalServerError, gin.H{"state": "error", "message": "Internal server error."})
				}
			}
		}()
		c.Next()
	}
}

// Timeout 让数据库查询沿用客户端取消信号并受请求时限约束。
func Timeout(limit time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), limit)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
