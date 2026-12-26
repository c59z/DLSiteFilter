package logging

import (
	"context"

	"go.uber.org/zap"
)

type requestKey struct{}

// WithRequest 将请求标识绑定到当前请求的日志。
func WithRequest(ctx context.Context, base *zap.Logger, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, base.With(zap.String("request_id", id)))
}

// FromContext 优先使用请求日志，后台任务使用基础日志。
func FromContext(ctx context.Context, base *zap.Logger) *zap.Logger {
	if value, ok := ctx.Value(requestKey{}).(*zap.Logger); ok {
		return value
	}
	return base
}
