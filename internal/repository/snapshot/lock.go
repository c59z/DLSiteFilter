package snapshot

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
)

// 文件的独占创建在宿主机和容器间互斥。只有识别出本程序留下的失效锁才允许接管。
func acquireLock(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	switch {
	case err == nil:
		if err = markLock(file); err != nil {
			releaseFile(file)
		}
	case errors.Is(err, os.ErrExist):
		file, err = recoverLock(path)
	}
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("目录已锁定 %s，若上次异常退出，请确认没有其他任务持锁再手动处理", path)
	}
	if err != nil {
		return nil, fmt.Errorf("获取锁 %s: %w", path, err)
	}
	return sync.OnceFunc(func() { releaseFile(file) }), nil
}

func ownsPath(file *os.File) bool {
	held, err := file.Stat()
	if err != nil || !held.Mode().IsRegular() {
		return false
	}
	current, err := os.Lstat(file.Name())
	return err == nil && current.Mode().IsRegular() && os.SameFile(held, current)
}

func releaseFile(file *os.File) {
	owned := ownsPath(file)
	// Linux 必须先移除持锁的目录项再关闭句柄。Windows 要先关闭句柄才允许删除。
	if runtime.GOOS == "windows" {
		_ = file.Close()
	} else {
		defer file.Close()
	}
	if owned {
		_ = os.Remove(file.Name())
	}
}
