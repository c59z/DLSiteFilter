package config

import (
	"errors"
	"net"
	"strconv"
	"strings"
)

// Config 保留已有 config.yaml 的字段名。
type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Zap      Zap      `yaml:"log"`
}

// Server 指定 HTTP 服务监听地址。
type Server struct {
	Address string `yaml:"address"`
}

// Database 指向同一快照的 SQLite 文件和翻译表。
type Database struct {
	Directory string `yaml:"directory"`
}

// Validate 在打开文件和监听端口前检查配置。
func (c Config) Validate() error {
	_, port, err := net.SplitHostPort(c.Server.Address)
	n, parseErr := strconv.Atoi(port)
	switch {
	case err != nil || parseErr != nil || n < 1 || n > 65535:
		return errors.New("server.address must contain a host and port 1-65535")
	case strings.TrimSpace(c.Database.Directory) == "":
		return errors.New("database.directory is required")
	case c.Zap.Filename != "" && c.Zap.MaxSize <= 0:
		return errors.New("log.max_size_mb must be positive")
	case c.Zap.MaxAge < 0:
		return errors.New("log.max_age_days cannot be negative")
	case c.Zap.MaxBackups < 0:
		return errors.New("log.max_backups cannot be negative")
	}
	return nil
}
