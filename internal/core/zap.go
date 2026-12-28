package core

import (
	"fmt"
	"os"
	"path/filepath"

	"dlsitefilter/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// InitLogger 创建进程日志及关闭函数。
func InitLogger(zapConfig config.Zap) (*zap.Logger, func(), error) {
	var logLevel zapcore.Level
	if err := logLevel.UnmarshalText([]byte(zapConfig.Level)); err != nil {
		return nil, nil, fmt.Errorf("invalid log.level: %w", err)
	}

	var writers []zapcore.WriteSyncer
	var file *lumberjack.Logger
	if zapConfig.Filename != "" {
		if err := os.MkdirAll(filepath.Dir(zapConfig.Filename), 0755); err != nil {
			return nil, nil, fmt.Errorf("create log directory: %w", err)
		}
		file = &lumberjack.Logger{
			Filename:   zapConfig.Filename,
			MaxSize:    zapConfig.MaxSize,
			MaxAge:     zapConfig.MaxAge,
			MaxBackups: zapConfig.MaxBackups,
			Compress:   zapConfig.Compress,
		}
		writers = append(writers, zapcore.AddSync(file))
	}

	if zapConfig.IsConsolePrint {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}
	if len(writers) == 0 {
		return nil, nil, fmt.Errorf("no zap log output configured")
	}
	writeSyncer := zapcore.Lock(zapcore.NewMultiWriteSyncer(writers...))

	encoder := getEncoder()

	core := zapcore.NewCore(encoder, writeSyncer, logLevel)
	logger := zap.New(core, zap.AddCaller())
	closeLogger := func() {
		_ = logger.Sync()
		if file != nil {
			_ = file.Close()
		}
	}
	return logger, closeLogger, nil
}

func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}

// InitSyncLogger 将逐日进度与网站请求日志分开，继承文件日志的轮转设置。
func InitSyncLogger(cfg config.Zap) (*zap.Logger, func(), error) {
	dir := "logs"
	if cfg.Filename != "" {
		dir = filepath.Dir(cfg.Filename)
	}
	cfg.Filename = filepath.Join(dir, "sync.log")
	cfg.IsConsolePrint = false
	cfg.Level = "info"
	if cfg.MaxSize == 0 {
		cfg.MaxSize = 20
	}
	return InitLogger(cfg)
}
