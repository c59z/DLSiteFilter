package sqlite

import (
	"strings"

	"dlsitefilter/internal/domain/search"

	"gorm.io/gorm"
)

// 使用同一个转义规则处理搜索词和屏蔽词，避免把 % 与 _ 当作通配符。
func literalPattern(keyword string) string {
	escaped := strings.ReplaceAll(keyword, "!", "!!")
	escaped = strings.ReplaceAll(escaped, "%", "!%")
	escaped = strings.ReplaceAll(escaped, "_", "!_")
	return "%" + escaped + "%"
}

func applyLimits(db *gorm.DB, limits search.Limits) *gorm.DB {
	if limits.MaxPrice != nil {
		db = db.Where("price <= ?", *limits.MaxPrice)
	}
	if limits.MinRate > 0 {
		db = db.Where("rate >= ?", limits.MinRate)
	}
	if limits.MinDownloads > 0 {
		db = db.Where("dlCount >= ?", limits.MinDownloads)
	}
	if len(limits.BlockedIDs) > 0 {
		db = db.Where("[index] NOT IN ?", limits.BlockedIDs)
	}
	if len(limits.BlockedMakers) > 0 {
		db = db.Where("maker NOT IN ?", limits.BlockedMakers)
	}
	for _, tag := range limits.BlockedGenres {
		db = db.Where("tags NOT LIKE ?", "%#"+tag+"#%")
	}
	for _, keyword := range limits.BlockedKeywords {
		pattern := literalPattern(keyword)
		db = db.Where("name NOT LIKE ? ESCAPE '!' AND maker NOT LIKE ? ESCAPE '!'", pattern, pattern)
	}
	return db
}
