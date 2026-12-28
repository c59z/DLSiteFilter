package snapshot

import (
	"errors"
	"os"
	"syscall"
)

const linuxLockMarker = "DLSiteFilter Linux flock v1\n"

func tryFlock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// 先持有内核锁再写标记。文件系统不提供 flock 时继续使用保守的空锁文件。
func markLock(file *os.File) error {
	if err := tryFlock(file); err != nil {
		if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EOPNOTSUPP) {
			return nil
		}
		return err
	}
	if _, err := file.WriteString(linuxLockMarker); err != nil {
		return err
	}
	return file.Sync()
}

// 进程退出时内核会自动释放 flock。直接接管原文件，避免删除后重建留下竞争窗口。
func recoverLock(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(linuxLockMarker)) {
		return nil, os.ErrExist
	}
	file, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if tryFlock(file) == nil && validLockMarker(file) && ownsPath(file) {
		return file, nil
	}
	_ = file.Close()
	return nil, os.ErrExist
}

func validLockMarker(file *os.File) bool {
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(linuxLockMarker)) {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return false
	}
	var marker [len(linuxLockMarker)]byte
	_, err = file.ReadAt(marker[:], 0)
	return err == nil && string(marker[:]) == linuxLockMarker
}
