package route

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/mcpserver"
	"mcp-minimax-h3/internal/models"
)

// routeTestTaskRepository 是 HTTP MCP 链路测试使用的空任务仓储。
type routeTestTaskRepository struct{}

// Create 忽略测试任务创建记录。
func (*routeTestTaskRepository) Create(
	context.Context,
	models.CreateVideoTaskInput,
	models.CreateVideoTaskOutput,
) error {
	return nil
}

// UpdateTask 忽略测试单任务刷新。
func (*routeTestTaskRepository) UpdateTask(context.Context, models.VideoTask) error {
	return nil
}

// UpdateTasks 忽略测试任务列表刷新。
func (*routeTestTaskRepository) UpdateTasks(context.Context, []models.VideoTask) error {
	return nil
}

// MarkHandled 忽略测试删除状态写入。
func (*routeTestTaskRepository) MarkHandled(context.Context, string, string) error {
	return nil
}

// GetArchive 忽略 HTTP 路由测试中的归档状态读取。
func (*routeTestTaskRepository) GetArchive(
	context.Context,
	string,
) (models.VideoArchive, bool, error) {
	return models.VideoArchive{}, false, nil
}

// UpdateArchive 忽略 HTTP 路由测试中的归档状态写入。
func (*routeTestTaskRepository) UpdateArchive(
	context.Context,
	string,
	models.VideoArchive,
) (bool, error) {
	return true, nil
}

// TestHealthz 验证 Gin 健康检查返回稳定 JSON。
func TestHealthz(t *testing.T) {
	router := newTestRouter(config.Default().HTTP)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.String() != `{"status":"ok"}` {
		t.Fatalf("body = %q, want health JSON", response.Body.String())
	}
}

// TestBearerAuth 验证 Bearer 鉴权的成功和失败分支。
func TestBearerAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/protected", bearerAuth("secret"), func(ctx *gin.Context) {
		ctx.Status(http.StatusNoContent)
	})

	for _, test := range []struct {
		name       string
		header     string
		wantStatus int
	}{
		{name: "missing", wantStatus: http.StatusUnauthorized},
		{name: "wrong", header: "Bearer wrong", wantStatus: http.StatusUnauthorized},
		{name: "valid", header: "Bearer secret", wantStatus: http.StatusNoContent},
		{name: "case insensitive scheme", header: "bearer secret", wantStatus: http.StatusNoContent},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			request.Header.Set("Authorization", test.header)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

// TestBearerAuthDisabled 验证空令牌配置不会阻断请求。
func TestBearerAuthDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/public", bearerAuth(""), func(ctx *gin.Context) {
		ctx.Status(http.StatusNoContent)
	})
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/public", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

// TestCORSRejectsUntrustedOrigin 验证 Gin CORS 中间件拒绝未配置来源。
func TestCORSRejectsUntrustedOrigin(t *testing.T) {
	router := newTestRouter(config.Default().HTTP)
	request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

// TestCORSAllowsConfiguredOriginPreflight 验证可信来源的预检请求。
func TestCORSAllowsConfiguredOriginPreflight(t *testing.T) {
	cfg := config.Default().HTTP
	router := newTestRouter(cfg)
	request := httptest.NewRequest(http.MethodOptions, "/mcp", nil)
	request.Header.Set("Origin", cfg.AllowedOrigins[0])
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	request.Header.Set("Access-Control-Request-Headers", "Authorization,Content-Type,Mcp-Session-Id")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != cfg.AllowedOrigins[0] {
		t.Fatalf("allow origin = %q, want %q", response.Header().Get("Access-Control-Allow-Origin"), cfg.AllowedOrigins[0])
	}
}

// TestCORSAllowsWildcardOriginPreflight 验证星号配置允许任意来源并返回通配响应头。
func TestCORSAllowsWildcardOriginPreflight(t *testing.T) {
	cfg := config.Default().HTTP
	cfg.AllowedOrigins = []string{"*"}
	router := newTestRouter(cfg)
	request := httptest.NewRequest(http.MethodOptions, "/mcp", nil)
	request.Header.Set("Origin", "https://arbitrary.example")
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	request.Header.Set("Access-Control-Request-Headers", "Authorization,Content-Type,Mcp-Session-Id")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("allow origin = %q, want *", response.Header().Get("Access-Control-Allow-Origin"))
	}
}

// TestMCPAllowsForwardedNonLoopbackHost 验证反向代理保留外部 Host 时不会触发 SDK 的 localhost 防护。
func TestMCPAllowsForwardedNonLoopbackHost(t *testing.T) {
	router := newTestRouter(config.Default().HTTP)
	request := httptest.NewRequest(
		http.MethodPost,
		"/mcp",
		strings.NewReader(
			`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"proxy-test","version":"test"}}}`,
		),
	)
	request.Host = "192.168.2.2"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	request = request.WithContext(context.WithValue(
		request.Context(),
		http.LocalAddrContextKey,
		&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8088},
	))

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusOK, response.Body.String())
	}
}

// TestMCPToolCallThroughGin 验证标准 MCP 客户端可通过 Gin 调用无副作用预检工具。
func TestMCPToolCallThroughGin(t *testing.T) {
	cfg := config.Default()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := mcpserver.New(cfg, &routeTestTaskRepository{}, logger).Build()
	httpServer := httptest.NewServer(NewRouter(cfg.HTTP, server, logger).Handler())
	defer httpServer.Close()

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: httpServer.URL + cfg.HTTP.Path,
	}, nil)
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "validate_video_task",
		Arguments: map[string]any{
			"model":      "MiniMax-H3",
			"resolution": "2K",
			"duration":   5,
			"ratio":      "16:9",
			"content": []any{
				map[string]any{"type": "text", "text": "测试视频"},
			},
		},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if result.IsError || len(result.Content) == 0 {
		t.Fatalf("CallTool() result = %#v, want successful content", result)
	}
	if err := session.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// newTestRouter 创建丢弃日志输出的 Gin 测试路由。
func newTestRouter(cfg config.HTTPConfig) *gin.Engine {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := mcp.NewServer(&mcp.Implementation{Name: "test-server", Version: "test"}, nil)
	return NewRouter(cfg, server, logger).Handler()
}
