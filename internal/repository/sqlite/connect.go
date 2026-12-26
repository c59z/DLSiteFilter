package sqlite

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"dlsitefilter/internal/domain/catalog"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Repository 持有当前快照的只读连接。
type Repository struct {
	db   *gorm.DB
	path string
}

// Open 以只读方式打开已有文件，禁止自动建库和迁移。
func Open(dir string) (*Repository, error) {
	path := filepath.Join(dir, "works.sqlite")
	u := url.URL{Path: filepath.ToSlash(path)}
	db, err := gorm.Open(sqlite.Open("file:"+u.EscapedPath()+"?mode=ro"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return &Repository{db: db, path: path}, nil
}

// Close 释放连接池。
func (r *Repository) Close() error {
	db, err := r.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}

// Info 按返回非空编号数量与文件的 UTC 修改时间。
func (r *Repository) Info(ctx context.Context) (catalog.Info, error) {
	stat, err := os.Stat(r.path)
	if err != nil {
		return catalog.Info{}, fmt.Errorf("stat catalog: %w", err)
	}
	var count int64
	if err := r.db.WithContext(ctx).Model(&workRow{}).Select("index").Count(&count).Error; err != nil {
		return catalog.Info{}, fmt.Errorf("count works: %w", err)
	}
	return catalog.Info{Length: count, ModifiedAt: stat.ModTime().UTC()}, nil
}
