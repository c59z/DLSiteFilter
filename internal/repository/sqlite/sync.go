package sqlite

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dlsitefilter/internal/domain/syncer"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Writer 仅供同步命令写入作品库，独立于查询服务的只读连接。
type Writer struct {
	db *gorm.DB
}

// OpenWriter 打开指定目录的作品库。首次同步时保留现有作品表和索引。
func OpenWriter(ctx context.Context, dir string) (*Writer, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create catalog directory: %w", err)
	}
	path := filepath.Join(dir, "works.sqlite")
	u := url.URL{Path: filepath.ToSlash(path)}
	dsn := "file:" + u.EscapedPath() + "?mode=rwc&_txlock=immediate&_pragma=busy_timeout(5000)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, fmt.Errorf("open %s for sync: %w", path, err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("open sync connection: %w", err)
	}
	pool.SetMaxOpenConns(1)
	if err := db.WithContext(ctx).Transaction(prepareSync); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("prepare sync: %w", err)
	}
	return &Writer{db: db}, nil
}

// Close 释放写入连接。
func (w *Writer) Close() error {
	pool, err := w.db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}

// SaveDay 将当天的作品与进度一起提交。限量采集和刷新统计均不推进日期。
func (w *Writer) SaveDay(ctx context.Context, day string, records []syncer.Record, complete, refresh bool) (syncer.Changes, error) {
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return syncer.Changes{}, fmt.Errorf("invalid sync date: %w", err)
	}
	var changes syncer.Changes
	err := w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, record := range records {
			if err := saveRecord(tx, record, refresh, &changes); err != nil {
				return fmt.Errorf("save work %q: %w", record.ID, err)
			}
		}
		if !refresh {
			if err := saveTags(tx, day, records); err != nil {
				return err
			}
		}
		if !complete {
			return nil
		}
		if !refresh {
			if err := completeDay(tx, day); err != nil {
				return err
			}
		}
		return tx.Where("day = ? AND refresh = ?", day, refresh).Delete(&syncFailure{}).Error
	})
	if err != nil {
		return syncer.Changes{}, fmt.Errorf("save day %s: %w", day, err)
	}
	return changes, nil
}

func saveRecord(tx *gorm.DB, record syncer.Record, refresh bool, changes *syncer.Changes) error {
	if record.ID == "" {
		return fmt.Errorf("missing work ID")
	}
	fields := map[string]any{
		"inservice":   record.InService,
		"price":       record.Price,
		"dlCount":     record.DLCount,
		"rate":        record.Rate,
		"rateCount":   record.RateCount,
		"reviewCount": record.ReviewCount,
	}
	if !refresh {
		if record.RegisteredAt.IsZero() {
			return fmt.Errorf("missing registration time")
		}
		fields["ageCategory"] = record.AgeCategory
		fields["sexCategory"] = record.SexCategory
		fields["name"] = record.Name
		fields["description"] = record.Description
		fields["fileType"] = record.FileType
		fields["maker"] = record.Maker
		fields["type"] = record.Type
		fields["tags"] = "#" + strings.Join(record.Tags, "#") + "#"
		fields["siteId"] = record.SiteID
		fields["options"] = "#" + strings.Join(record.Options, "#") + "#"
		fields["registDate"] = record.RegisteredAt.UTC().Format(time.DateTime)
		fields["makerId"] = record.MakerID
	}

	// 已有作品库的编号可能只有普通索引。事务提前取得写锁，避免并发插入相同编号。
	var matches int64
	if err := tx.Model(&workRow{}).Where("[index] = ?", record.ID).Where(fields).Count(&matches).Error; err != nil {
		return err
	}
	if matches > 0 {
		changes.Skipped++
		return nil
	}
	result := tx.Model(&workRow{}).Where("[index] = ?", record.ID).Updates(fields)
	if result.Error != nil {
		return result.Error
	}
	switch {
	case result.RowsAffected > 0:
		changes.Updated++
	case refresh:
		changes.Skipped++
	default:
		fields["index"] = record.ID
		if err := tx.Model(&workRow{}).Create(fields).Error; err != nil {
			return err
		}
		changes.Inserted++
	}
	return nil
}
