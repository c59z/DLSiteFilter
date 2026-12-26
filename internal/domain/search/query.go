package search

import (
	"errors"
	"regexp"
	"time"

	"dlsitefilter/internal/domain/catalog"
)

// Query 表达一次作品发现查询。页码从 1 开始，评分按十分之一星计。
type Query struct {
	Limits
	Query           string   `json:"query"`
	Page            int      `json:"page"`
	PageSize        int      `json:"page_size"`
	Sort            string   `json:"sort"`
	Categories      []string `json:"categories"`
	IncludedGenres  []string `json:"included_genres"`
	ExcludedGenres  []string `json:"excluded_genres"`
	Ages            string   `json:"ages"`
	Date            string   `json:"date"`
	ExcludedOptions []string `json:"excluded_options"`
}

// Result 的总数已应用全部规则，作品只包含当前页。
type Result struct {
	Works []catalog.Work
	Total int64
}

var (
	categoryID = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	optionID   = regexp.MustCompile(`^(AIG|AIP|GRO|MEN)$`)
	ageMask    = regexp.MustCompile(`^[01]{3}$`)
)

// Validate 检查查询边界，保证分页偏移量可在 32 位环境下表示。
func (q Query) Validate() error {
	switch {
	case q.Query != "" && !validText(q.Query):
		return errors.New("query")
	case q.Page < 1 || q.Page > 1_000_000:
		return errors.New("page")
	case q.PageSize < 1 || q.PageSize > 48:
		return errors.New("page_size")
	case !validList(q.Categories, 100, categoryID.MatchString):
		return errors.New("categories")
	case !validList(q.IncludedGenres, 5, genreID.MatchString):
		return errors.New("included_genres")
	case !validList(q.ExcludedGenres, 5, genreID.MatchString):
		return errors.New("excluded_genres")
	case !ageMask.MatchString(q.Ages):
		return errors.New("ages")
	case !validList(q.ExcludedOptions, 4, optionID.MatchString):
		return errors.New("excluded_options")
	}
	switch q.Sort {
	case "popular", "latest", "rating", "price_asc", "price_desc":
	default:
		return errors.New("sort")
	}
	if q.Date != "" {
		if _, err := time.Parse(time.DateOnly, q.Date); err != nil {
			return errors.New("date")
		}
	}
	return q.Limits.Validate()
}

// IsWorkID 判断搜索词是否为完整作品编号。
func IsWorkID(value string) bool {
	return workID.MatchString(value)
}
