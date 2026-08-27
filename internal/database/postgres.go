// Package database 初始化并管理 XORM PostgreSQL 连接。
package database

import (
	"context"
	"log/slog"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"xorm.io/xorm"
	xormlog "xorm.io/xorm/log"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// OpenPostgres 创建 XORM 引擎、校验连接并按配置同步任务记录表。
func OpenPostgres(
	ctx context.Context,
	cfg config.DatabaseConfig,
	logger *slog.Logger,
) (*xorm.Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}
	connectionString, err := cfg.ConnectionString()
	if err != nil {
		logger.Error(err.Error())
		return nil, err
	}
	engine, err := xorm.NewEngine("pgx", connectionString)
	if err != nil {
		logger.Error(err.Error())
		return nil, err
	}
	engine.SetLogger(xormlog.DiscardLogger{})
	engine.SetMaxOpenConns(cfg.MaxOpenConns)
	engine.SetMaxIdleConns(cfg.MaxIdleConns)
	engine.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSeconds) * time.Second)
	engine.TZLocation = time.UTC
	engine.DatabaseTZ = time.UTC

	startupContext, cancel := context.WithTimeout(
		ctx,
		time.Duration(cfg.ConnectTimeoutSeconds)*time.Second,
	)
	defer cancel()
	if err = engine.PingContext(startupContext); err != nil {
		logger.Error(err.Error())
		closeEngine(engine, logger)
		return nil, err
	}
	if cfg.AutoMigrate {
		if err = engine.Context(startupContext).Sync2(
			new(models.VideoTaskRecord),
			new(models.VideoUpscaleTaskRecord),
		); err != nil {
			logger.Error(err.Error())
			closeEngine(engine, logger)
			return nil, err
		}
	}
	return engine, nil
}

// closeEngine 关闭初始化失败的 XORM 引擎并记录关闭错误。
func closeEngine(engine *xorm.Engine, logger *slog.Logger) {
	if err := engine.Close(); err != nil {
		logger.Error(err.Error())
	}
}
