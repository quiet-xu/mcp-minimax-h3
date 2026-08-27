// Package route 使用 Gin 注册 Streamable HTTP MCP 路由和通用中间件。
package route

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-minimax-h3/internal/config"
)

// Router 保存 Gin 路由所需的 HTTP 配置、MCP 服务和日志。
type Router struct {
	cfg    config.HTTPConfig
	server *mcp.Server
	logger *slog.Logger
}

// NewRouter 创建 Streamable HTTP MCP 的 Gin 路由注册器。
func NewRouter(cfg config.HTTPConfig, server *mcp.Server, logger *slog.Logger) *Router {
	if logger == nil {
		logger = slog.Default()
	}
	return &Router{
		cfg:    cfg,
		server: server,
		logger: logger,
	}
}

// Handler 构建 Gin 引擎，并注册健康检查和 MCP 端点。
func (r *Router) Handler() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(r.accessLog())
	corsConfig := cors.Config{
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			"Origin",
			"Accept",
			"Authorization",
			"Content-Type",
			"Last-Event-ID",
			"Mcp-Protocol-Version",
			"Mcp-Session-Id",
		},
		ExposeHeaders: []string{
			"Mcp-Protocol-Version",
			"Mcp-Session-Id",
		},
		MaxAge: 12 * time.Hour,
	}
	if len(r.cfg.AllowedOrigins) == 1 && r.cfg.AllowedOrigins[0] == "*" {
		corsConfig.AllowAllOrigins = true
	} else {
		corsConfig.AllowOrigins = r.cfg.AllowedOrigins
	}
	engine.Use(cors.New(corsConfig))

	engine.GET("/healthz", r.healthz)
	engine.Any(r.cfg.Path, bearerAuth(r.cfg.BearerToken), gin.WrapH(r.mcpHandler()))
	return engine
}

// mcpHandler 将官方 SDK 的 Streamable HTTP Handler 交给 Gin 端点承载。
func (r *Router) mcpHandler() http.Handler {
	return mcp.NewStreamableHTTPHandler(
		func(_ *http.Request) *mcp.Server {
			return r.server
		},
		&mcp.StreamableHTTPOptions{
			Stateless: r.cfg.Stateless,
			// DisableLocalhostProtection 允许可信反向代理保留外部 Host 后转发到本机监听地址。
			DisableLocalhostProtection: true,
		},
	)
}

// healthz 返回不包含内部依赖信息的进程存活状态。
func (r *Router) healthz(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// accessLog 记录请求方法、路径、状态码和处理耗时。
func (r *Router) accessLog() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		r.logger.Info(
			"HTTP 请求完成",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"status", ctx.Writer.Status(),
			"duration", time.Since(start).Round(time.Millisecond),
		)
	}
}

// bearerAuth 在配置访问令牌时通过 Gin 中间件校验 Authorization 头。
func bearerAuth(expectedToken string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if expectedToken == "" {
			ctx.Next()
			return
		}
		scheme, token, ok := strings.Cut(ctx.GetHeader("Authorization"), " ")
		authorized := ok &&
			strings.EqualFold(scheme, "Bearer") &&
			subtle.ConstantTimeCompare([]byte(token), []byte(expectedToken)) == 1
		if !authorized {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		ctx.Next()
	}
}
