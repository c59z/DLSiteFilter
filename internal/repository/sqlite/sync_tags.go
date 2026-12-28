package sqlite

import (
	"context"
	"fmt"

	"dlsitefilter/internal/domain/syncer"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 与日期进度一起持久化。名称按作品日期取最新值，不依赖网络请求完成的顺序。
type syncTag struct {
	ID    string `gorm:"primaryKey"`
	Label string
	Day   string
}

func saveTags(tx *gorm.DB, day string, records []syncer.Record) error {
	seen := make(map[string]bool)
	for _, record := range records {
		for id, name := range record.TagNames {
			if seen[id] {
				continue
			}
			seen[id] = true
			tag := syncTag{ID: id, Label: name, Day: day}
			err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{"day", "label"}),
				Where:     clause.Where{Exprs: []clause.Expression{clause.Lte{Column: "day", Value: day}}},
			}).Create(&tag).Error
			if err != nil {
				return fmt.Errorf("保存作品标签 %s: %w", id, err)
			}
		}
	}
	return nil
}

// DiscoveredTags 读取作品目录额外提供的日文标签。旧版副本尚无此表。
func (r *Repository) DiscoveredTags(ctx context.Context) (map[string]string, error) {
	db := r.db.WithContext(ctx)
	if !db.Migrator().HasTable(&syncTag{}) {
		return nil, ctx.Err()
	}
	var tags []syncTag
	if err := db.Find(&tags).Error; err != nil {
		return nil, fmt.Errorf("读取作品标签: %w", err)
	}
	names := make(map[string]string, len(tags))
	for _, tag := range tags {
		names[tag.ID] = tag.Label
	}
	return names, nil
}
