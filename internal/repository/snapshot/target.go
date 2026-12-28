package snapshot

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// CheckTarget 防止手动指定的采集路径落在网站根目录或已发布的版本目录中。
func CheckTarget(root, target string) error {
	root, err := resolvedPath(root)
	if err != nil {
		return err
	}
	target, err = resolvedPath(target)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		if !strings.EqualFold(filepath.VolumeName(root), filepath.VolumeName(target)) {
			return nil
		}
		return err
	}
	if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return errors.New("同步副本必须放在网站数据目录之外")
	}
	return nil
}

// 尚未创建的目录也要检查其已有父目录，避免通过目录链接指向网站数据。
func resolvedPath(dir string) (string, error) {
	path, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	base := path
	for {
		resolved, err := filepath.EvalSymlinks(base)
		if err == nil {
			rest, err := filepath.Rel(base, path)
			if err != nil {
				return "", err
			}
			return filepath.Join(resolved, rest), nil
		}
		if !errors.Is(err, os.ErrNotExist) || base == filepath.Dir(base) {
			return "", err
		}
		base = filepath.Dir(base)
	}
}
