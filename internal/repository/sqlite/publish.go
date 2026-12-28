package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// VerifySnapshot 只读校验库结构和作品的标签引用。逐行检查，避免整库加载到内存。
func (r *Repository) VerifySnapshot(ctx context.Context, hasGenre func(string) bool) (int64, error) {
	db := r.db.WithContext(ctx)
	var result string
	if err := db.Raw("PRAGMA quick_check(1)").Row().Scan(&result); err != nil {
		return 0, fmt.Errorf("check catalog integrity: %w", err)
	}
	if result != "ok" {
		return 0, fmt.Errorf("catalog integrity: %s", result)
	}

	// 查询服务会使用作品表的全部列，提前发现缺列的旧文件。
	if err := db.Session(&gorm.Session{QueryFields: true}).Limit(1).Find(&[]workRow{}).Error; err != nil {
		return 0, fmt.Errorf("verify catalog columns: %w", err)
	}
	rows, err := db.Model(&workRow{}).Select("[index], tags").Rows()
	if err != nil {
		return 0, fmt.Errorf("read catalog tags: %w", err)
	}
	defer rows.Close()
	var count int64
	for rows.Next() {
		var id string
		var tags sql.NullString
		if err := rows.Scan(&id, &tags); err != nil {
			return 0, fmt.Errorf("check work: %w", err)
		}
		if id == "" {
			return 0, errors.New("empty work ID")
		}
		for _, code := range splitCodes(tags.String) {
			if !hasGenre(code) {
				return 0, fmt.Errorf("作品 %s 引用了缺少向量的标签 %s", id, code)
			}
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("check catalog rows: %w", err)
	}
	if count == 0 {
		return 0, errors.New("作品库为空，取消发布")
	}
	return count, nil
}

// VerifyCoverage 按编号顺序合并扫描两个只读索引，确保候选库保留所有已上线作品。
func (r *Repository) VerifyCoverage(ctx context.Context, previous *Repository, total int64) error {
	info, err := previous.Info(ctx)
	if err != nil {
		return err
	}
	if total < info.Length {
		return fmt.Errorf("采集副本只有 %d 部作品，少于网站现有的 %d 部，取消发布", total, info.Length)
	}
	orderedIDs := func(repo *Repository) (*sql.Rows, error) {
		return repo.db.WithContext(ctx).Model(&workRow{}).Select("[index]").Order("[index] COLLATE BINARY").Rows()
	}
	oldIDs, err := orderedIDs(previous)
	if err != nil {
		return fmt.Errorf("读取网站作品编号: %w", err)
	}
	defer oldIDs.Close()
	newIDs, err := orderedIDs(r)
	if err != nil {
		return fmt.Errorf("读取采集副本编号: %w", err)
	}
	defer newIDs.Close()

	var candidate string
	for oldIDs.Next() {
		var existing string
		if err := oldIDs.Scan(&existing); err != nil {
			return err
		}
		for candidate < existing && newIDs.Next() {
			if err := newIDs.Scan(&candidate); err != nil {
				return err
			}
		}
		if err := newIDs.Err(); err != nil {
			return err
		}
		if candidate != existing {
			return fmt.Errorf("采集副本缺少已上线作品 %s，取消发布", existing)
		}
	}
	return oldIDs.Err()
}
