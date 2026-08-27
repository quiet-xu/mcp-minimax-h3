// Package main 提供 mcp-minimax-h3 的进程入口。
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/database"
	"mcp-minimax-h3/internal/logging"
	"mcp-minimax-h3/internal/mcpserver"
	"mcp-minimax-h3/internal/repository"
	"mcp-minimax-h3/internal/transport"
)

func main() {
	os.Exit(run())
}

// run 完成进程装配，并通过退出码向服务管理器报告启动或运行失败。
func run() int {
	configPath := flag.String("config", "config.yaml", "mcp-minimax-h3 配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("加载配置失败", "error", err, "path", *configPath)
		return 1
	}

	logger, err := logging.New(cfg.Logging)
	if err != nil {
		slog.Error("初始化日志失败", "error", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseEngine, err := database.OpenPostgres(ctx, cfg.Database, logger)
	if err != nil {
		logger.Error(err.Error())
		return 1
	}
	defer func() {
		if err := databaseEngine.Close(); err != nil {
			logger.Error(err.Error())
		}
	}()
	taskRepository := repository.NewXORMTaskRepository(
		databaseEngine,
		cfg.Database.StoreRequestPayload,
		logger,
	)
	upscaleTaskRepository := repository.NewXORMUpscaleTaskRepository(
		databaseEngine,
		cfg.Database.StoreRequestPayload,
		logger,
	)

	mcpServer := mcpserver.New(cfg, taskRepository, logger).
		WithUpscaleTaskRepository(upscaleTaskRepository).
		Build()
	if err := transport.Run(ctx, cfg.HTTP, mcpServer, logger); err != nil {
		if errors.Is(err, context.Canceled) {
			return 0
		}
		logger.Error("MCP 服务运行失败", "error", err)
		return 1
	}
	return 0
}
