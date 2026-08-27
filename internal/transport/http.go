// Package transport 运行 Gin Streamable HTTP MCP 服务。
package transport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/route"
)

// Run 启动 Streamable HTTP 端点与健康检查，并在取消时优雅停机。
func Run(ctx context.Context, cfg config.HTTPConfig, server *mcp.Server, logger *slog.Logger) error {
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           route.NewRouter(cfg, server, logger).Handler(),
		ReadHeaderTimeout: time.Duration(cfg.ReadHeaderTimeoutSeconds) * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return
		}
		serverErrors <- nil
	}()
	logger.Info(
		"MCP 服务已启动",
		"transport", config.TransportStreamableHTTP,
		"addr", cfg.Addr,
		"path", cfg.Path,
		"stateless", cfg.Stateless,
		"auth_enabled", cfg.BearerToken != "",
	)

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(
			context.Background(),
			time.Duration(cfg.ShutdownTimeoutSeconds)*time.Second,
		)
		defer cancel()
		if err := httpServer.Shutdown(shutdownContext); err != nil {
			logger.Error("关闭 HTTP MCP 服务失败", "error", err)
			return err
		}
		if err := <-serverErrors; err != nil {
			return err
		}
		logger.Info("MCP 服务已停止")
		return nil
	}
}
