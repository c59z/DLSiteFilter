package search

import (
	"context"
	"strings"

	"dlsitefilter/internal/domain/search"
)

// Repository 只读取经过筛选的当前页及其总数。
type Repository interface {
	SearchWorks(context.Context, search.Query) (search.Result, error)
}

// Service 处理作品目录检索和编号规范化。
type Service struct {
	repo Repository
}

// NewService 绑定作品查询仓储。
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Search 允许输入小写编号或纯数字编号，普通关键词保留原文。
func (s *Service) Search(ctx context.Context, query search.Query) (search.Result, error) {
	query.Query = strings.TrimSpace(query.Query)
	switch {
	case search.IsWorkID(strings.ToUpper(query.Query)):
		query.Query = strings.ToUpper(query.Query)
	case search.IsWorkID("RJ" + query.Query):
		query.Query = "RJ" + query.Query
	}
	return s.repo.SearchWorks(ctx, query)
}
