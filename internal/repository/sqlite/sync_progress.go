package sqlite

import (
	"context"
	"fmt"
	"time"

	"dlsitefilter/internal/domain/syncer"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 首次打开时冻结基准日，避免限量试跑写入的作品日期被误认为已完整同步。
type syncDay struct {
	Day      string `gorm:"primaryKey"`
	Baseline bool
}

// 失败记录独立于已完成日期，刷新失败不会破坏已有的采集进度。
type syncFailure struct {
	Reason  string
	Day     string `gorm:"primaryKey"`
	Refresh bool   `gorm:"primaryKey"`
}

func prepareSync(tx *gorm.DB) error {
	m := tx.Migrator()
	if !m.HasTable(&workRow{}) {
		if err := m.CreateTable(&workRow{}); err != nil {
			return fmt.Errorf("create works table: %w", err)
		}
	}
	if !m.HasTable(&syncFailure{}) {
		if err := m.CreateTable(&syncFailure{}); err != nil {
			return fmt.Errorf("create sync failures: %w", err)
		}
	}
	if !m.HasColumn(&syncFailure{}, "Reason") {
		if err := m.AddColumn(&syncFailure{}, "Reason"); err != nil {
			return fmt.Errorf("add sync failure reason: %w", err)
		}
	}
	if !m.HasTable(&syncTag{}) {
		if err := m.CreateTable(&syncTag{}); err != nil {
			return fmt.Errorf("create sync tags: %w", err)
		}
	}
	if m.HasTable(&syncDay{}) {
		return nil
	}
	if err := m.CreateTable(&syncDay{}); err != nil {
		return fmt.Errorf("create sync days: %w", err)
	}
	baseline, err := registrationDay(tx)
	if err != nil {
		return err
	}
	return tx.Create(&syncDay{Day: baseline, Baseline: true}).Error
}

func registrationDay(db *gorm.DB) (string, error) {
	// 库中上架时间为 UTC，按日本日期判断完成日。
	var day string
	if err := db.Model(&workRow{}).Select("CASE WHEN MAX(registDate) IS NULL THEN '' ELSE date(MAX(registDate), '+9 hours') END").Row().Scan(&day); err != nil {
		return "", fmt.Errorf("read latest registration: %w", err)
	}
	return day, nil
}

// SetBaseline 只为尚无起点的空库设定初始基准，避免先完成的后续日期抢占起点。
func (w *Writer) SetBaseline(ctx context.Context, day string) error {
	return w.db.WithContext(ctx).Model(&syncDay{}).
		Where("day = ? AND baseline = ?", "", true).Update("day", day).Error
}

// CompletedDays 一次查出范围内实际提交过的日期。初始基准不代表手动补录过该日。
func (w *Writer) CompletedDays(ctx context.Context, start, end string) (map[string]bool, error) {
	var days []string
	// 强制重采若失败，保留旧的完成进度，但再次指定该日期时要允许补采。
	db := w.db.WithContext(ctx)
	failed := db.Model(&syncFailure{}).Select("day").Where("refresh = ?", false)
	if err := db.Model(&syncDay{}).
		Where("day BETWEEN ? AND ? AND baseline = ?", start, end, false).
		Where("day NOT IN (?)", failed).Pluck("day", &days).Error; err != nil {
		return nil, fmt.Errorf("read completed days: %w", err)
	}
	completed := make(map[string]bool, len(days))
	for _, day := range days {
		completed[day] = true
	}
	return completed, nil
}

// RecordFailure 记录本次未完成的日期，多次失败只保留一条。
func (w *Writer) RecordFailure(ctx context.Context, failure syncer.Failure) error {
	row := syncFailure{Day: failure.Day, Refresh: failure.Refresh, Reason: failure.Reason}
	return w.db.WithContext(ctx).Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"reason"})}).Create(&row).Error
}

func completeDay(tx *gorm.DB, day string) error {
	// 空库的第一个完整日确定起点。之后补录更早的日期不改变起点。
	result := tx.Model(&syncDay{}).Where("day = ? AND baseline = ?", "", true).Update("day", day)
	if result.Error != nil || result.RowsAffected > 0 {
		return result.Error
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&syncDay{Day: day}).Error
}

// Status 返回当前作品数与连续完成的最后一天。跳过的日期补齐后自动接上后续完整日。
func (w *Writer) Status(ctx context.Context) (syncer.Status, error) {
	return readSyncStatus(w.db.WithContext(ctx))
}

// SyncStatus 只读查询进度。没有同步记录的库按最晚上架时间推断基准日。
func (r *Repository) SyncStatus(ctx context.Context) (syncer.Status, error) {
	return readSyncStatus(r.db.WithContext(ctx))
}

func readSyncStatus(db *gorm.DB) (syncer.Status, error) {
	var status syncer.Status
	if err := db.Model(&workRow{}).Select("index").Count(&status.Total).Error; err != nil {
		return syncer.Status{}, fmt.Errorf("count synced works: %w", err)
	}
	if !db.Migrator().HasTable(&syncDay{}) {
		var err error
		status.Through, err = registrationDay(db)
		return status, err
	}
	if db.Migrator().HasTable(&syncFailure{}) {
		if err := db.Model(&syncFailure{}).Select("*").Order("day, refresh").Find(&status.Failures).Error; err != nil {
			return syncer.Status{}, fmt.Errorf("read sync failures: %w", err)
		}
	}
	var baseline syncDay
	if err := db.Where("baseline = ?", true).Take(&baseline).Error; err != nil {
		return syncer.Status{}, fmt.Errorf("load sync baseline: %w", err)
	}
	if baseline.Day == "" {
		return status, nil
	}
	through, err := time.Parse(time.DateOnly, baseline.Day)
	if err != nil {
		return syncer.Status{}, fmt.Errorf("parse sync baseline: %w", err)
	}
	var days []string
	if err := db.Model(&syncDay{}).Where("day > ?", baseline.Day).Order("day").Pluck("day", &days).Error; err != nil {
		return syncer.Status{}, fmt.Errorf("load completed days: %w", err)
	}
	for _, day := range days {
		next := through.AddDate(0, 0, 1)
		if next.Format(time.DateOnly) != day {
			break
		}
		through = next
	}
	status.Through = through.Format(time.DateOnly)
	return status, nil
}
