package config

// Zap 控制日志级别、输出位置和文件轮转。
type Zap struct {
	Level          string `yaml:"level"`
	Filename       string `yaml:"file"`
	MaxSize        int    `yaml:"max_size_mb"`
	MaxBackups     int    `yaml:"max_backups"`
	MaxAge         int    `yaml:"max_age_days"`
	Compress       bool   `yaml:"compress"`
	IsConsolePrint bool   `yaml:"is_console_print"`
}
