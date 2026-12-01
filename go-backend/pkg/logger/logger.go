package logger

import (
	"io"
	"log"
	"log/slog"
	"os"

	"main/pkg/config"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Init 按配置初始化日志输出：级别、文件滚动、压缩，并接管标准库 log 输出
func Init(cfg config.LogConfig) {
	var writer io.Writer = os.Stdout
	if cfg.Filename != "" {
		fileWriter := &lumberjack.Logger{
			Filename:   cfg.Filename,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		writer = io.MultiWriter(os.Stdout, fileWriter)
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
	})))

	// 现有代码使用标准库 log，统一重定向到同一 writer
	log.SetOutput(writer)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
