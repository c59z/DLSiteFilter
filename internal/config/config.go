package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// Config 保留已有 config.yaml 的字段名。
type Config struct {
	Server   Server   `yaml:"server"`
	Database Database `yaml:"database"`
	Sync     Sync     `yaml:"sync"`
	Zap      Zap      `yaml:"log"`
}

// Server 指定 HTTP 服务监听地址和 API 访问限制。
type Server struct {
	Limits  Limits `yaml:"limits"`
	Address string `yaml:"address"`
}

// Limits 控制单个访客的请求频率和全站相似度计算并发数。
type Limits struct {
	RequestsPerMinute     int      `yaml:"requests_per_minute"`
	Burst                 int      `yaml:"burst"`
	SimilarityConcurrency int      `yaml:"similarity_concurrency"`
	TrustedProxies        []string `yaml:"trusted_proxies"`
}

// DefaultLimits 为未配置限流的旧配置文件提供默认值。
func DefaultLimits() Limits {
	return Limits{RequestsPerMinute: 120, Burst: 20, SimilarityConcurrency: 1}
}

// Database 指向同一快照的 SQLite 文件和翻译表。
type Database struct {
	Directory string `yaml:"directory"`
}

// Sync 指定每日作品采集的并发上限和日本时间的启动时刻。
type Sync struct {
	Workers int    `yaml:"workers"`
	Time    string `yaml:"time"`
}

// Validate 在打开文件和监听端口前检查配置。
func (c Config) Validate() error {
	limits := c.Server.Limits
	if limits.RequestsPerMinute < 1 || limits.RequestsPerMinute > 1000000 || limits.Burst < 1 || limits.Burst > 1000000 {
		return errors.New("server.limits.requests_per_minute and burst must be between 1 and 1000000")
	}
	if limits.SimilarityConcurrency < 1 || limits.SimilarityConcurrency > 64 {
		return errors.New("server.limits.similarity_concurrency must be between 1 and 64")
	}
	for _, cidr := range limits.TrustedProxies {
		if _, err := netip.ParsePrefix(cidr); err != nil {
			return fmt.Errorf("invalid server.limits.trusted_proxies: %w", err)
		}
	}
	_, port, err := net.SplitHostPort(c.Server.Address)
	n, parseErr := strconv.Atoi(port)
	_, timeErr := time.Parse("15:04", c.Sync.Time)
	switch {
	case err != nil || parseErr != nil || n < 1 || n > 65535:
		return errors.New("server.address must contain a host and port 1-65535")
	case strings.TrimSpace(c.Database.Directory) == "":
		return errors.New("database.directory is required")
	case c.Sync.Workers < 1 || c.Sync.Workers > 32:
		return errors.New("sync.workers must be between 1 and 32")
	case len(c.Sync.Time) != len("15:04") || timeErr != nil:
		return errors.New("sync.time must be in HH:MM format (00:00-23:59 JST)")
	case c.Zap.Filename != "" && c.Zap.MaxSize <= 0:
		return errors.New("log.max_size_mb must be positive")
	case c.Zap.MaxAge < 0:
		return errors.New("log.max_age_days cannot be negative")
	case c.Zap.MaxBackups < 0:
		return errors.New("log.max_backups cannot be negative")
	}
	return nil
}
