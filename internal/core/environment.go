package core

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"

	"dlsitefilter/internal/config"

	"github.com/joho/godotenv"
)

// environment 只保存当前进程需要的设置，不修改系统环境变量。
type environment struct {
	configFile  string
	address     string
	port        string
	databaseDir string
	syncWorkers string
	syncTime    string
}

func loadEnvironment(path string) (environment, error) {
	values, err := godotenv.Read(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// 解析错误可能包含配置原文，避免把内容写入日志。
		if errors.Is(err, os.ErrPermission) {
			return environment{}, fmt.Errorf("read %s: %w", path, err)
		}
		return environment{}, fmt.Errorf("cannot read or parse %s", path)
	}

	lookup := func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return values[key]
	}
	env := environment{
		configFile:  lookup("DLSITE_CONFIG_FILE"),
		address:     lookup("DLSITE_ADDR"),
		port:        lookup("WEB_PORT"),
		databaseDir: lookup("DLSITE_DATABASE_DIR"),
		syncWorkers: lookup("DLSITE_SYNC_WORKERS"),
		syncTime:    lookup("DLSITE_SYNC_TIME"),
	}
	if env.configFile == "" {
		env.configFile = "config.yaml"
	}
	return env, nil
}

func (env environment) apply(cfg *config.Config) error {
	if env.databaseDir != "" {
		cfg.Database.Directory = env.databaseDir
	}
	if env.syncWorkers != "" {
		workers, err := strconv.Atoi(env.syncWorkers)
		if err != nil {
			return errors.New("DLSITE_SYNC_WORKERS must be an integer")
		}
		cfg.Sync.Workers = workers
	}
	if env.syncTime != "" {
		cfg.Sync.Time = env.syncTime
	}
	switch {
	case env.address != "":
		cfg.Server.Address = env.address
	case env.port != "":
		port, err := strconv.Atoi(env.port)
		if err != nil || port < 1 || port > 65535 {
			return errors.New("WEB_PORT must be between 1 and 65535")
		}
		host, _, err := net.SplitHostPort(cfg.Server.Address)
		if err != nil {
			return fmt.Errorf("invalid server.address: %w", err)
		}
		cfg.Server.Address = net.JoinHostPort(host, env.port)
	}
	return cfg.Validate()
}
