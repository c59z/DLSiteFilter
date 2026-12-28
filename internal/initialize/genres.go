package initialize

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"dlsitefilter/internal/repository/dlsite"
	"dlsitefilter/internal/repository/embedding"
	"dlsitefilter/internal/repository/locales"
	"dlsitefilter/internal/repository/snapshot"
	"dlsitefilter/internal/repository/sqlite"
	"dlsitefilter/internal/usecase/genres"
)

// InitGenreSync 锁定副本目录，选择在线目录或本地保存的原始响应。
func InitGenreSync(ctx context.Context, source, target, input string, interval time.Duration) (*genres.Service, func(), error) {
	release, err := snapshot.PrepareGenres(ctx, source, target)
	if err != nil {
		return nil, nil, err
	}
	return InitGenreService(target, input, interval), release, nil
}

// InitGenreService 装配由调用方持有副本锁的标签处理服务。
func InitGenreService(target, input string, interval time.Duration) *genres.Service {
	var catalog genres.Source
	if input != "" {
		catalog = dlsite.NewGenreFiles(input)
	} else {
		catalog = dlsite.NewClient(interval)
	}
	return genres.NewService(catalog, locales.NewGenreStore(target), embedding.Encoder{})
}

// DiscoveredTags 只读打开副本读取待补标签。仅维护标签目录时可以没有作品库。
func DiscoveredTags(ctx context.Context, dir string) (map[string]string, error) {
	if _, err := os.Stat(filepath.Join(dir, "works.sqlite")); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	repo, err := sqlite.Open(dir)
	if err != nil {
		return nil, err
	}
	tags, err := repo.DiscoveredTags(ctx)
	return tags, errors.Join(err, repo.Close())
}
