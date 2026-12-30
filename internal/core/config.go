package core

import (
	"fmt"
	"os"

	"dlsitefilter/internal/config"

	"gopkg.in/yaml.v3"
)

// InitConfig 读取项目根目录的可选 .env，再加载 YAML 并应用环境覆盖。
func InitConfig() (config.Config, error) {
	return loadConfig(".env")
}

func loadConfig(envFile string) (config.Config, error) {
	env, err := loadEnvironment(envFile)
	if err != nil {
		return config.Config{}, err
	}
	file, err := os.Open(env.configFile)
	if err != nil {
		return config.Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	cfg := config.Config{
		Server: config.Server{Limits: config.DefaultLimits()},
		Sync:   config.Sync{Workers: 3, Time: "02:00"},
		Zap:    config.Zap{Level: "info", IsConsolePrint: true},
	}
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return config.Config{}, fmt.Errorf("decode %s: %w", env.configFile, err)
	}
	if err := env.apply(&cfg); err != nil {
		return config.Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}
