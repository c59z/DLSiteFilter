package sqlite

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dlsitefilter/internal/domain/catalog"
)

// workRow 仅在仓储内映射旧库的混合大小写列名。
type workRow struct {
	ID          string `gorm:"column:index;primaryKey"`
	AgeCategory int    `gorm:"column:ageCategory"`
	SexCategory int    `gorm:"column:sexCategory"`
	InService   int    `gorm:"column:inservice"`
	Name        string
	Description *string
	FileType    string `gorm:"column:fileType"`
	Maker       string
	Type        string
	Price       int
	Tags        string
	SiteID      string `gorm:"column:siteId"`
	Options     string
	DLCount     int `gorm:"column:dlCount"`
	Rate        int
	ReviewCount int       `gorm:"column:reviewCount"`
	ReleaseDate time.Time `gorm:"column:registDate"`
	MakerID     string    `gorm:"column:makerId"`
	RateCount   int       `gorm:"column:rateCount"`
}

func (workRow) TableName() string { return "maniax" }

func (row workRow) work() catalog.Work {
	return catalog.Work{
		ID:          row.ID,
		AgeCategory: row.AgeCategory,
		SexCategory: row.SexCategory,
		InService:   row.InService,
		Name:        row.Name,
		Description: row.Description,
		FileType:    row.FileType,
		Maker:       row.Maker,
		Type:        row.Type,
		Price:       row.Price,
		Tags:        splitCodes(row.Tags),
		SiteID:      row.SiteID,
		Options:     splitCodes(row.Options),
		DLCount:     row.DLCount,
		Rate:        row.Rate,
		ReviewCount: row.ReviewCount,
		ReleaseDate: row.ReleaseDate.Format(time.DateOnly),
		MakerID:     row.MakerID,
		RateCount:   row.RateCount,
	}
}

// 以 # 分隔编号；空字段在 API 中应输出 []。
func splitCodes(value string) []string {
	if value == "" {
		return []string{}
	}
	return strings.FieldsFunc(value, func(r rune) bool { return r == '#' })
}

// FindWorks 用一次参数化查询读取整批作品。
func (r *Repository) FindWorks(ctx context.Context, ids []string) ([]catalog.Work, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []workRow
	if err := r.db.WithContext(ctx).Find(&rows, ids).Error; err != nil {
		return nil, fmt.Errorf("find works: %w", err)
	}
	works := make([]catalog.Work, 0, len(rows))
	for _, row := range rows {
		works = append(works, row.work())
	}
	return works, nil
}
