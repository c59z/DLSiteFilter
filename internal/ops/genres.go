package ops

import (
	"context"
	"errors"
	"fmt"
	"io"

	"dlsitefilter/internal/initialize"
	"dlsitefilter/internal/repository/dlsite"
	"dlsitefilter/internal/usecase/genres"
)

func syncGenres(ctx context.Context, source string, opts syncOptions, output io.Writer) error {
	service, release, err := initialize.InitGenreSync(ctx, source, opts.out, opts.genreInput, opts.interval)
	if err != nil {
		return err
	}
	defer release()

	switch {
	case opts.vectors:
		fmt.Fprintln(output, "检查本地标签向量…")
	case opts.genreInput != "":
		fmt.Fprintln(output, "从本地响应合并标签及译名…")
	default:
		fmt.Fprintln(output, "读取三个分区的五语标签、作品类型和作品数量…")
	}
	tags, err := initialize.DiscoveredTags(ctx, opts.out)
	if err != nil {
		return err
	}
	result, err := service.Sync(ctx, genres.Options{Catalog: !opts.vectors, Force: opts.request.Force, Discovered: tags})
	if errors.Is(err, dlsite.ErrRegionRestricted) {
		return fmt.Errorf("%w，可使用 -genre-input 导入已保存的目录响应", err)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "标签 %d  作品类型 %d  新增 %d  日文改名 %d  计算向量 %d  复用向量 %d\n",
		result.Genres, result.Formats, result.Added, result.Renamed, result.Computed, result.Genres-result.Computed)
	if result.Saved {
		fmt.Fprintln(output, "已校验并更新副本", opts.out)
	} else {
		fmt.Fprintln(output, "数据无变化，保留现有文件和备份。")
	}
	return nil
}
