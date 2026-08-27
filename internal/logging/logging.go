// Package logging 创建写入 stderr 的结构化服务日志。
package logging

import (
	"errors"
	"log/slog"
	"os"

	"mcp-minimax-h3/internal/config"
)

// New 根据配置创建写入 stderr 的 slog Logger。
func New(cfg config.LoggingConfig) (*slog.Logger, error) {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return nil, errors.New("不支持的日志级别")
	}

	options := &slog.HandlerOptions{
		AddSource: true,
		Level:     level,
	}
	if cfg.Format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, options)), nil
	}
	if cfg.Format == "text" {
		return slog.New(slog.NewTextHandler(os.Stderr, options)), nil
	}
	return nil, errors.New("不支持的日志格式")
}
