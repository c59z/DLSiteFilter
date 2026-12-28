package snapshot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var releaseName = regexp.MustCompile(`^v[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[0-9]+$`)

// Resolve 只读解析当前数据目录。未发布时直接使用原始目录，损坏的标记不会触发静默回退。
func Resolve(root string) (string, error) {
	if root == "" {
		return "", errors.New("网站数据目录不能为空")
	}
	if _, err := inspect([]string{root}, true); err != nil {
		return "", err
	}
	name, err := readMarker(filepath.Join(root, "CURRENT"))
	if errors.Is(err, os.ErrNotExist) {
		return root, nil
	}
	if err != nil {
		return "", err
	}
	if name == "." {
		return "", errors.New("CURRENT 只允许指向发布版本")
	}
	return releasePath(root, name)
}

func versionName(root, dir string) string {
	if dir == root {
		return "."
	}
	return filepath.Base(dir)
}

func releasePath(root, name string) (string, error) {
	if name == "." {
		return root, nil
	}
	if !releaseName.MatchString(name) {
		return "", fmt.Errorf("非法数据版本名 %q", name)
	}
	releases := filepath.Join(root, "releases")
	dir := filepath.Join(releases, name)
	if _, err := inspect([]string{releases, dir}, true); err != nil {
		return "", err
	}
	marker, err := readMarker(filepath.Join(dir, ".published"))
	if err != nil {
		return "", fmt.Errorf("读取版本 %s 的发布标记: %w", name, err)
	}
	if marker != name {
		return "", fmt.Errorf("版本 %s 的发布标记不匹配", name)
	}
	return dir, nil
}

func readMarker(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 100 {
		return "", fmt.Errorf("非法版本标记文件 %s", path)
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(strings.TrimSuffix(string(buf), "\n"), "\r")
	if name != "." && !releaseName.MatchString(name) {
		return "", fmt.Errorf("非法版本标记 %s", path)
	}
	return name, nil
}

func lockPublication(ctx context.Context, root string) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if root == "" {
		return nil, errors.New("网站数据目录不能为空")
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	if _, err := inspect([]string{root}, true); err != nil {
		return nil, err
	}
	return acquireLock(filepath.Join(root, ".publish.lock"))
}

// CURRENT 是唯一生效点。先保存回退目标，切换失败时还原原有的回退标记。
func switchVersion(ctx context.Context, root, previous, next string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	prev, current := filepath.Join(root, "PREVIOUS"), filepath.Join(root, "CURRENT")
	old, err := readMarker(prev)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := writeMarker(prev, previous); err != nil {
		return err
	}
	if next == "." {
		err = os.Remove(current)
	} else {
		err = writeMarker(current, next)
	}
	if err == nil {
		// 旧目录可能在回退后再次下线，宽限期从本次切换开始计算。
		if previous != "." {
			now := time.Now()
			_ = os.Chtimes(filepath.Join(root, "releases", previous), now, now)
		}
		return nil
	}
	if old == "" {
		return errors.Join(err, os.Remove(prev))
	}
	return errors.Join(err, writeMarker(prev, old))
}

func writeMarker(path, value string) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".marker-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err := temp.Chmod(0644); err != nil {
		return errors.Join(err, temp.Close())
	}
	_, err = temp.WriteString(value + "\n")
	if err := errors.Join(err, temp.Sync(), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// 清理只处理发布器创建的完整目录。保留最新三版和正在使用或可回退的版本。
func pruneReleases(releases, current, previous string, now time.Time) {
	entries, err := os.ReadDir(releases)
	if err != nil {
		return
	}
	kept := 0
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		name := entry.Name()
		if !entry.IsDir() || !releaseName.MatchString(name) {
			continue
		}
		dir := filepath.Join(releases, name)
		if marker, err := readMarker(filepath.Join(dir, ".published")); err != nil || marker != name {
			continue
		}
		kept++
		if kept <= 3 || name == current || name == previous {
			continue
		}
		// 允许服务完成热切换，使旧连接和在途查询有时间退出。
		if info, err := entry.Info(); err != nil || now.Sub(info.ModTime()) < time.Minute {
			continue
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != len(releaseFiles)+1 {
			continue
		}
		paths := []string{filepath.Join(dir, ".published")}
		for _, file := range releaseFiles {
			paths = append(paths, filepath.Join(dir, file))
		}
		if existing, err := inspect(paths, false); err != nil || len(existing) != len(paths) {
			continue
		}
		_ = os.RemoveAll(dir)
	}
}
