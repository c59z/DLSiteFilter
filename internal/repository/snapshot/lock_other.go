//go:build !linux

package snapshot

import "os"

// 其他平台保留独占创建的空文件，不接管既有锁。
func markLock(*os.File) error { return nil }

func recoverLock(string) (*os.File, error) { return nil, os.ErrExist }
