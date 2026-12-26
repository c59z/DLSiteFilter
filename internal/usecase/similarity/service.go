package similarity

import (
	"context"
	"slices"

	"dlsitefilter/internal/domain/similarity"
)

// Repository 顺序读取筛选后的作品，回调返回错误时停止。
type Repository interface {
	VisitCandidates(context.Context, similarity.Filter, func(similarity.Candidate) error) error
}

// QueryError 表示可以直接向调用方说明的查询问题。
type QueryError string

func (e QueryError) Error() string { return string(e) }

// Service 持有共享的标签空间和作品类型字典。
type Service struct {
	repo    Repository
	space   *similarity.Space
	formats map[string]bool
}

// NewService 创建相似作品查询服务。
func NewService(repo Repository, space *similarity.Space, formats map[string]bool) *Service {
	return &Service{repo: repo, space: space, formats: formats}
}

func (s *Service) validate(q similarity.Query) error {
	f := q.Filter
	for _, id := range f.Included {
		if slices.Contains(f.Excluded, id) {
			return QueryError("Invalid query.")
		}
	}
	for _, group := range []struct {
		ids     []string
		message QueryError
	}{
		{q.Genres, "Invalid genres."},
		{f.Included, "Invalid included genres."},
		{f.Excluded, "Invalid excluded genres."},
	} {
		for _, id := range group.ids {
			if !s.space.HasGenre(id) {
				return group.message
			}
		}
	}
	for _, id := range f.Categories {
		if !s.formats[id] {
			return QueryError("Invalid categories.")
		}
	}
	return nil
}

// Search 统计所有候选，只保留分数最高的 240 项。
func (s *Service) Search(ctx context.Context, q similarity.Query) (similarity.Result, error) {
	var result similarity.Result
	if err := s.validate(q); err != nil {
		return result, err
	}
	scorer, err := s.space.NewScorer(q)
	if err != nil {
		return result, err
	}

	best := make(ranking, 0, maxResults)
	err = s.repo.VisitCandidates(ctx, q.Filter, func(work similarity.Candidate) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		score, err := scorer.Score(work)
		if err != nil {
			return err
		}
		result.Count++
		best.add(similarity.Match{ID: work.ID, Score: score})
		return nil
	})
	if err != nil {
		return similarity.Result{}, err
	}
	if result.Count == 0 {
		return result, QueryError("No similar works found.")
	}
	result.Matches = best.sorted()
	return result, nil
}
