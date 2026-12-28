package snapshot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"dlsitefilter/internal/repository/locales"
	"dlsitefilter/internal/repository/sqlite"
)

// 比较时先看小文件，只有目录和向量都相同时才对比作品库。
var releaseFiles = []string{"genre_table.json", "workformat.json", "genre_vec.json", database}

// Publish 将已停止写入的采集副本发布为不可变版本。调用方须持有副本锁，返回 Web 实际读取的目录。
func Publish(ctx context.Context, sourceDir, root string) (string, error) {
	if sourceDir == "" {
		return "", errors.New("采集副本目录不能为空")
	}
	unlock, err := lockPublication(ctx, root)
	if err != nil {
		return "", err
	}
	defer unlock()

	active, err := Resolve(root)
	if err != nil {
		return "", err
	}
	releases := filepath.Join(root, "releases")
	dirs := []string{sourceDir, root, releases}
	if active != root {
		dirs = append(dirs, active)
	}
	if _, err := inspect(dirs, true); err != nil {
		return "", err
	}
	files, err := inspectRelease(sourceDir, active)
	if err != nil {
		return "", err
	}
	// 首次发布仍要校验原始数据。后续相同副本不轮换版本，保留现有回退点。
	if active != root {
		unchanged, err := sameRelease(ctx, files, sourceDir, active)
		if err != nil {
			return "", err
		}
		if unchanged {
			return active, nil
		}
	}
	if err := os.MkdirAll(releases, 0755); err != nil {
		return "", err
	}

	name := "v" + time.Now().UTC().Format("20060102T150405.000000000Z") + "-"
	dest, err := os.MkdirTemp(releases, name)
	if err != nil {
		return "", fmt.Errorf("创建发布目录: %w", err)
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(dest)
		}
	}()
	if err := copyRelease(ctx, sourceDir, dest, files); err != nil {
		return "", err
	}
	baseline := active
	if active == root && files[filepath.Join(root, database)] == nil {
		baseline = ""
	}
	if _, err := validateRelease(ctx, dest, baseline); err != nil {
		return "", err
	}
	name = filepath.Base(dest)
	if err := os.WriteFile(filepath.Join(dest, ".published"), []byte(name+"\n"), 0644); err != nil {
		return "", err
	}
	if err := os.Chmod(dest, 0755); err != nil {
		return "", err
	}
	previous := versionName(root, active)
	if err := switchVersion(ctx, root, previous, name); err != nil {
		return "", err
	}
	published = true
	pruneReleases(releases, name, previous, time.Now())
	return dest, nil
}

// Rollback 校验并切回上次发布前的数据，切换成功后可以再次回退至原版本。
func Rollback(ctx context.Context, root string) (string, error) {
	unlock, err := lockPublication(ctx, root)
	if err != nil {
		return "", err
	}
	defer unlock()
	current, err := Resolve(root)
	if err != nil {
		return "", err
	}
	previous, err := readMarker(filepath.Join(root, "PREVIOUS"))
	if err != nil {
		return "", fmt.Errorf("读取上一版本: %w", err)
	}
	dir, err := releasePath(root, previous)
	if err != nil {
		return "", err
	}
	if dir == current {
		return "", errors.New("没有不同的上一版本")
	}
	if _, err := validateRelease(ctx, dir, ""); err != nil {
		return "", fmt.Errorf("回退校验失败: %w", err)
	}
	if err := switchVersion(ctx, root, versionName(root, current), previous); err != nil {
		return "", err
	}
	return dir, nil
}

func inspectRelease(source, active string) (map[string]os.FileInfo, error) {
	for _, dir := range []string{source, active} {
		if err := checkJournals(filepath.Join(dir, database)); err != nil {
			return nil, err
		}
	}
	var paths []string
	for _, file := range releaseFiles {
		paths = append(paths, filepath.Join(source, file), filepath.Join(active, file))
	}
	files, err := inspect(paths, false)
	if err != nil {
		return nil, err
	}
	for _, name := range releaseFiles {
		if files[filepath.Join(source, name)] == nil {
			return nil, fmt.Errorf("采集副本缺少 %s", name)
		}
	}
	return files, nil
}

func sameRelease(ctx context.Context, files map[string]os.FileInfo, source, active string) (bool, error) {
	for _, name := range releaseFiles {
		a, b := files[filepath.Join(source, name)], files[filepath.Join(active, name)]
		if b == nil || a.Size() != b.Size() {
			return false, nil
		}
	}
	for _, name := range releaseFiles {
		src := filepath.Join(source, name)
		same, err := sameContents(ctx, src, filepath.Join(active, name), files[src].Size())
		if err != nil || !same {
			return false, err
		}
	}
	return true, checkJournals(filepath.Join(source, database))
}

func sameContents(ctx context.Context, left, right string, size int64) (bool, error) {
	a, err := os.Open(left)
	if err != nil {
		return false, err
	}
	defer a.Close()
	b, err := os.Open(right)
	if err != nil {
		return false, err
	}
	defer b.Close()
	x, y := make([]byte, 128*1024), make([]byte, 128*1024)
	for size > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		n := min(size, int64(len(x)))
		if _, err := io.ReadFull(a, x[:n]); err != nil {
			return false, err
		}
		if _, err := io.ReadFull(b, y[:n]); err != nil {
			return false, err
		}
		if !bytes.Equal(x[:n], y[:n]) {
			return false, nil
		}
		size -= n
	}
	return true, nil
}

func copyRelease(ctx context.Context, source, dest string, files map[string]os.FileInfo) error {
	for _, name := range releaseFiles {
		src, dst := filepath.Join(source, name), filepath.Join(dest, name)
		if err := copyFile(ctx, src, dst, files[src]); err != nil {
			return fmt.Errorf("发布 %s: %w", name, err)
		}
		if err := os.Chmod(dst, 0644); err != nil {
			return err
		}
	}
	return checkJournals(filepath.Join(source, database))
}

func validateRelease(ctx context.Context, dir, baseline string) (int64, error) {
	var paths []string
	for _, name := range releaseFiles {
		paths = append(paths, filepath.Join(dir, name))
	}
	if _, err := inspect(paths, false); err != nil {
		return 0, err
	}
	if err := checkJournals(filepath.Join(dir, database)); err != nil {
		return 0, err
	}
	if _, err := locales.Load(dir); err != nil {
		return 0, fmt.Errorf("发布前校验翻译: %w", err)
	}
	space, _, err := locales.LoadSpace(dir)
	if err != nil {
		return 0, fmt.Errorf("发布前校验向量: %w", err)
	}
	db, err := sqlite.Open(dir)
	if err != nil {
		return 0, err
	}
	total, err := db.VerifySnapshot(ctx, space.HasGenre)
	if err == nil && baseline != "" {
		var previous *sqlite.Repository
		previous, err = sqlite.Open(baseline)
		if err == nil {
			err = errors.Join(db.VerifyCoverage(ctx, previous, total), previous.Close())
		}
	}
	return total, errors.Join(err, db.Close())
}
