// Package syncer 定义作品同步使用的数据和进度。
package syncer

import (
	"time"

	"dlsitefilter/internal/domain/catalog"
)

// Record 保留作品的完整上架时间，避免只写入日期丢失时区信息。
type Record struct {
	catalog.Work
	RegisteredAt time.Time
	TagNames     map[string]string // 采集时为原始名称，提交时只保留目录之外的标签。
}

// Changes 统计本次提交的作品变更。
type Changes struct {
	Inserted int
	Updated  int
	Skipped  int
}

// Failure 区分同一天的作品采集失败和历史统计刷新失败。
type Failure struct {
	Day     string
	Refresh bool
	Reason  string
}

// Status 记录作品总量、按日本日期连续完成的最后一天和待重试日期。
type Status struct {
	Total    int64
	Through  string
	Failures []Failure
}
