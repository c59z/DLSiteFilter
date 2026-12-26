package catalog

import (
	"context"
	"errors"

	"dlsitefilter/internal/domain/catalog"
)

// MaxBatchSize 单次查询的编号上限，重复编号也计入。
const MaxBatchSize = 50

// ErrTooManyWorks 表示请求超过批量查询上限。
var ErrTooManyWorks = errors.New("too many work ids")

// Repository 提供查询用例所需的快照和作品数据。
type Repository interface {
	Info(context.Context) (catalog.Info, error)
	FindWorks(context.Context, []string) ([]catalog.Work, error)
}

// Service 使用同一份作品库和翻译快照。
type Service struct {
	repo    Repository
	locales map[string]catalog.Locale
}

// NewService 接收启动阶段加载的只读数据。
func NewService(repo Repository, locales map[string]catalog.Locale) *Service {
	return &Service{repo: repo, locales: locales}
}

// Info 读取当前作品库的统计信息。
func (s *Service) Info(ctx context.Context) (catalog.Info, error) {
	return s.repo.Info(ctx)
}

// Locale 仅在语言不受支持时回退到英文。
func (s *Service) Locale(lang string) catalog.Locale {
	if loc, ok := s.locales[lang]; ok {
		return loc
	}
	return s.locales["en_US"]
}

// Works 在访问仓储前限制批量大小并去重。
func (s *Service) Works(ctx context.Context, ids []string) ([]catalog.Work, error) {
	if len(ids) > MaxBatchSize {
		return nil, ErrTooManyWorks
	}
	seen := make(map[string]bool, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			unique = append(unique, id)
			seen[id] = true
		}
	}
	return s.repo.FindWorks(ctx, unique)
}
