package sqlite

import (
	"context"
	"fmt"

	"dlsitefilter/internal/domain/catalog"
	"dlsitefilter/internal/domain/search"

	"gorm.io/gorm"
)

// SearchWorks 先计算有效命中数，再读取一页作品。相同排序值按编号稳定分页。
func (r *Repository) SearchWorks(ctx context.Context, query search.Query) (search.Result, error) {
	db := r.db.WithContext(ctx).Model(&workRow{})
	db = applySearchFilters(db, query)

	result := search.Result{Works: make([]catalog.Work, 0, query.PageSize)}
	if err := db.Session(&gorm.Session{}).Count(&result.Total).Error; err != nil {
		return search.Result{}, fmt.Errorf("count matching works: %w", err)
	}
	offset := (query.Page - 1) * query.PageSize
	if int64(offset) >= result.Total {
		return result, nil
	}

	// 排序时只携带行号和排序键，降低长简介及大偏移量的临时表开销。
	order := searchOrder(query.Sort)
	selected := db.Select("rowid").Order(order).Limit(query.PageSize).Offset(offset)
	var rows []workRow
	err := r.db.WithContext(ctx).Where("rowid IN (?)", selected).Order(order).Find(&rows).Error
	if err != nil {
		return search.Result{}, fmt.Errorf("load matching works: %w", err)
	}
	for _, row := range rows {
		result.Works = append(result.Works, row.work())
	}
	return result, nil
}

func applySearchFilters(db *gorm.DB, query search.Query) *gorm.DB {
	switch {
	case search.IsWorkID(query.Query):
		db = db.Where("[index] = ?", query.Query)
	case query.Query != "":
		pattern := literalPattern(query.Query)
		db = db.Where("(name LIKE ? ESCAPE '!' OR maker LIKE ? ESCAPE '!')", pattern, pattern)
	}
	if query.Ages != "000" && query.Ages != "111" {
		var ages []int
		for i, selected := range query.Ages {
			if selected == '1' {
				ages = append(ages, i+1)
			}
		}
		db = db.Where("ageCategory IN ?", ages)
	}
	if query.Date != "" {
		db = db.Where("registDate >= ?", query.Date)
	}
	if len(query.Categories) > 0 {
		db = db.Where("type IN ?", query.Categories)
	}
	for _, genre := range query.IncludedGenres {
		db = db.Where("tags LIKE ?", "%#"+genre+"#%")
	}
	for _, genre := range query.ExcludedGenres {
		db = db.Where("tags NOT LIKE ?", "%#"+genre+"#%")
	}
	for _, option := range query.ExcludedOptions {
		db = db.Where("options NOT LIKE ?", "%#"+option+"#%")
	}
	return applyLimits(db, query.Limits)
}

func searchOrder(sort string) string {
	switch sort {
	case "latest":
		return "registDate DESC, [index] ASC"
	case "rating":
		return "rate DESC, rateCount DESC, [index] ASC"
	case "price_asc":
		return "price ASC, [index] ASC"
	case "price_desc":
		return "price DESC, [index] ASC"
	default:
		return "dlCount DESC, [index] ASC"
	}
}
