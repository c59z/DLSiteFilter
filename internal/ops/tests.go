package ops

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Test 临时还原归档测试，在 Go 模块根目录运行完整测试。
func Test(ctx context.Context) (result error) {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return fmt.Errorf("run from the module root: %w", err)
	}

	copies := make(testCopies)
	defer func() { result = errors.Join(result, copies.cleanup()) }()
	if err := copies.restore(root); err != nil {
		return err
	}

	cmd := exec.CommandContext(ctx, "go", "test", "-buildvcs=false", "-mod=readonly", "-count=1", "./...")
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if os.Getenv("GOCACHE") == "" {
		cmd.Env = append(os.Environ(), "GOCACHE="+filepath.Join(os.TempDir(), "yuki-test-cache"))
	}
	return cmd.Run()
}

type testCopies map[string][sha256.Size]byte

func (copies testCopies) restore(root string) error {
	archive := filepath.Join(root, ".local", "tests")
	err := filepath.WalkDir(archive, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(archive, path)
		if err != nil {
			return err
		}
		fixture := filepath.Dir(rel) == filepath.Join("tests", "testfixture") && strings.HasSuffix(rel, ".go")
		if !fixture && !strings.HasSuffix(rel, "_test.go") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return copies.create(target, data)
	})
	if err != nil {
		return fmt.Errorf("restore archived tests: %w", err)
	}
	if len(copies) == 0 {
		return errors.New("no archived tests in .local/tests")
	}
	return nil
}

func (copies testCopies) create(target string, data []byte) error {
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("refusing to overwrite %s", target)
	}
	if err != nil {
		return err
	}
	n, writeErr := file.Write(data)
	copies[target] = sha256.Sum256(data[:n])
	return errors.Join(writeErr, file.Close())
}

// 无论测试成功或失败，都只移除本次创建且内容未变的副本。
func (copies testCopies) cleanup() error {
	var result error
	for path, hash := range copies {
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || sha256.Sum256(data) != hash {
			result = errors.Join(result, err, fmt.Errorf("keeping changed test copy %s", path))
			continue
		}
		result = errors.Join(result, os.Remove(path))
	}
	return result
}
