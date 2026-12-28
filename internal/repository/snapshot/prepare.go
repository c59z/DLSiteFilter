// Package snapshot 准备同步使用的独立数据库副本。
package snapshot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const database = "works.sqlite"

// Prepare 独占目标目录，首次复制只读库，后续备份已有副本。调用方须在关闭写入连接后释放锁。
func Prepare(ctx context.Context, sourceDir, targetDir string) (func(), error) {
	return prepare(ctx, sourceDir, targetDir, false)
}

// PrepareGenres 与作品同步互斥。首次创建副本，后续仅更新标签，保留作品库及其备份。
func PrepareGenres(ctx context.Context, sourceDir, targetDir string) (func(), error) {
	return prepare(ctx, sourceDir, targetDir, true)
}

func prepare(ctx context.Context, sourceDir, targetDir string, genresOnly bool) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if sourceDir == "" || targetDir == "" {
		return nil, errors.New("同步源和目标目录不能为空")
	}
	sourceDir, targetDir = filepath.Clean(sourceDir), filepath.Clean(targetDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("创建同步目录: %w", err)
	}
	if _, err := inspect([]string{sourceDir, targetDir}, true); err != nil {
		return nil, err
	}
	release, err := Lock(targetDir)
	if err != nil {
		return nil, err
	}
	if err := prepareFiles(ctx, sourceDir, targetDir, genresOnly); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

// Lock 独占已有副本，发布期间禁止其他采集进程写入。
func Lock(targetDir string) (func(), error) {
	return acquireLock(filepath.Join(targetDir, ".sync.lock"))
}

func prepareFiles(ctx context.Context, sourceDir, targetDir string, genresOnly bool) error {
	source, target := filepath.Join(sourceDir, database), filepath.Join(targetDir, database)
	resources := []string{"genre_table.json", "genre_vec.json", "workformat.json"}
	paths := []string{source, target, target + ".bak"}
	for _, name := range resources {
		paths = append(paths, filepath.Join(sourceDir, name), filepath.Join(targetDir, name))
		if genresOnly {
			paths = append(paths, filepath.Join(targetDir, name+".bak"))
		}
	}
	existing, err := inspect(paths, false)
	if err != nil {
		return err
	}
	if err := checkJournals(target); err != nil {
		return err
	}
	if existing[target] == nil {
		if err := checkJournals(source); err != nil {
			return err
		}
	}
	// 副本存在部分标签资源时，缺失的向量由当前名称重新生成，避免混用来源目录的旧版本。
	if genresOnly {
		for _, name := range resources {
			if existing[filepath.Join(targetDir, name)] != nil {
				resources = nil
				break
			}
		}
	}
	for _, name := range resources {
		src, dst := filepath.Join(sourceDir, name), filepath.Join(targetDir, name)
		if existing[src] != nil && existing[dst] == nil {
			if err := copyFile(ctx, src, dst, existing[src]); err != nil {
				return fmt.Errorf("复制 %s: %w", name, err)
			}
		}
	}
	if existing[target] != nil {
		if genresOnly {
			return nil
		}
		source, target = target, target+".bak"
	}
	if existing[source] == nil {
		return nil
	}
	if err := copyFile(ctx, source, target, existing[source]); err != nil {
		return fmt.Errorf("保存数据库副本: %w", err)
	}
	return nil
}

// 路径字符串不同仍可能指向同一目录或同一个硬链接文件。
func inspect(paths []string, directories bool) (map[string]os.FileInfo, error) {
	existing := make(map[string]os.FileInfo)
	for _, path := range paths {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if (directories && !info.IsDir()) || (!directories && !info.Mode().IsRegular()) {
			return nil, fmt.Errorf("不支持的同步路径或链接: %s", path)
		}
		for other, seen := range existing {
			if os.SameFile(info, seen) {
				return nil, fmt.Errorf("同步路径必须互相独立: %s 和 %s", path, other)
			}
		}
		existing[path] = info
	}
	return existing, nil
}

func checkJournals(path string) error {
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		_, err := os.Lstat(path + suffix)
		if err == nil {
			return fmt.Errorf("检测到 %s，请先关闭写入程序并完成数据库检查点或恢复", path+suffix)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func copyFile(ctx context.Context, src, dst string, before os.FileInfo) error {
	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()
	temp, err := os.CreateTemp(filepath.Dir(dst), ".sync-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = io.Copy(temp, contextReader{ctx, input})
	if err == nil {
		err = temp.Sync()
	}
	if err := errors.Join(err, temp.Close(), ctx.Err()); err != nil {
		return err
	}
	after, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return fmt.Errorf("复制期间文件发生变化: %s", src)
	}
	if filepath.Base(src) == database {
		if err := checkJournals(src); err != nil {
			return err
		}
	}
	return os.Rename(temp.Name(), dst)
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
