package similarity

import (
	"time"

	"dlsitefilter/internal/domain/search"
)

// Query 将参与相似度计算的标签与限定候选范围的条件分开。
type Query struct {
	Genres         []string
	WeightFunc     int
	DownloadWeight int
	Filter         Filter
}

// Filter 只控制候选作品的范围。
type Filter struct {
	Limits          search.Limits
	ReferenceID     string
	Ages            []int
	Since           time.Time
	Categories      []string
	Included        []string
	Excluded        []string
	ExcludedOptions []string
	ExcludeLowRate  bool
}

// Candidate 是计算分数所需的最小作品信息。
type Candidate struct {
	ID        string
	Tags      []string
	Downloads int64
}

// Match 表示一个作品及其加权相似度。
type Match struct {
	ID    string
	Score float64
}

// Result 同时保留筛选后的总数和排名靠前的作品。
type Result struct {
	Count   int
	Matches []Match
}
