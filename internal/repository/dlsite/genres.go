package dlsite

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"dlsitefilter/internal/domain/genres"
)

func checkCatalog(site, locale string) error {
	switch site {
	case "maniax", "home", "girls-pro":
	default:
		return fmt.Errorf("unsupported catalog site %q", site)
	}
	switch locale {
	case "ja_JP", "en_US", "zh_CN", "zh_TW", "ko_KR":
		return nil
	default:
		return fmt.Errorf("unsupported catalog locale %q", locale)
	}
}

// Genres 读取单个分区一种语言的标签及作品类型。仅通过 Cookie 和请求头选语言，附加查询参数会返回 HTML 筛选页。
func (c *Client) Genres(ctx context.Context, site, locale string) (genres.Catalog, error) {
	if err := checkCatalog(site, locale); err != nil {
		return genres.Catalog{}, err
	}
	data, err := c.withRetry(ctx, func() ([]byte, time.Duration, error) {
		return c.get(ctx, "/"+site+"/fs/=/api_access/1", "application/json", locale)
	})
	if err != nil {
		return genres.Catalog{}, fmt.Errorf("get %s/%s genres: %w", site, locale, err)
	}
	return decodeGenres(data, locale)
}

// Counts 读取分区内每个标签的作品数量。
func (c *Client) Counts(ctx context.Context, site string) (map[string]int, error) {
	if err := checkCatalog(site, "ja_JP"); err != nil {
		return nil, err
	}
	data, err := c.withRetry(ctx, func() ([]byte, time.Duration, error) {
		return c.get(ctx, "/"+site+"/genre/list", "text/html", "ja_JP")
	})
	if err != nil {
		return nil, fmt.Errorf("get %s counts: %w", site, err)
	}
	return decodeCounts(data)
}

// GenreFiles 读取按分区归档的原始分类响应与标签统计页。
type GenreFiles struct{ dir string }

// NewGenreFiles 创建不发起网络请求的本地标签数据源。
func NewGenreFiles(dir string) *GenreFiles { return &GenreFiles{dir: dir} }

// Genres 从分区目录读取以语言代码命名的 JSON 文件。
func (f *GenreFiles) Genres(ctx context.Context, site, locale string) (genres.Catalog, error) {
	if err := checkCatalog(site, locale); err != nil {
		return genres.Catalog{}, err
	}
	data, err := f.read(ctx, site, locale+".json")
	if err != nil {
		return genres.Catalog{}, err
	}
	return decodeGenres(data, locale)
}

// Counts 读取分区目录中的 counts.html。
func (f *GenreFiles) Counts(ctx context.Context, site string) (map[string]int, error) {
	if err := checkCatalog(site, "ja_JP"); err != nil {
		return nil, err
	}
	data, err := f.read(ctx, site, "counts.html")
	if err != nil {
		return nil, err
	}
	return decodeCounts(data)
}

func (f *GenreFiles) read(ctx context.Context, site, name string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := filepath.Join(f.dir, site, name)
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open catalog: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) > maxResponseSize {
		return nil, fmt.Errorf("%s exceeds %d bytes", path, maxResponseSize)
	}
	return data, ctx.Err()
}
