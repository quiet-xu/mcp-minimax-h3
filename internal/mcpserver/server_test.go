package mcpserver

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// testTaskRepository 是 MCP Server 注册测试使用的空任务仓储。
type testTaskRepository struct{}

// testUpscaleTaskRepository 是 MCP Server 注册测试使用的空超分任务仓储。
type testUpscaleTaskRepository struct{}

// Create 忽略测试超分任务创建记录。
func (*testUpscaleTaskRepository) Create(
	context.Context,
	models.VideoUpscaleSubmitInput,
	models.CreateVideoUpscaleTaskOutput,
) error {
	return nil
}

// UpdateTask 忽略测试超分任务快照刷新。
func (*testUpscaleTaskRepository) UpdateTask(context.Context, models.VideoUpscaleTask) error {
	return nil
}

// testUpscaleClient 是 MCP 注册测试使用的空 LAS Client。
type testUpscaleClient struct{}

// testVideoArchiveClient 是 MCP 注册测试使用的空 TOS 归档 Client。
type testVideoArchiveClient struct{}

// testVideoUploadURLSigner 是 MCP 注册测试使用的空 TOS 上传 URL 签名器。
type testVideoUploadURLSigner struct{}

// Archive 返回固定的测试 TOS 地址。
func (*testVideoArchiveClient) Archive(context.Context, string, string) (string, error) {
	return "tos://archive-bucket/minimax-h3/archive/task-test.mp4", nil
}

// Sign 返回固定的测试上传地址和请求头。
func (*testVideoUploadURLSigner) Sign(
	context.Context,
	models.VideoUploadSignInput,
) (models.VideoUploadSignature, error) {
	return models.VideoUploadSignature{
		UploadURL: "https://archive-bucket.example.com/upload",
		Headers:   map[string]string{"Content-Type": "video/mp4"},
	}, nil
}

// Submit 返回固定的测试超分任务。
func (*testUpscaleClient) Submit(
	context.Context,
	models.VideoUpscaleSubmitInput,
) (models.CreateVideoUpscaleTaskOutput, error) {
	return models.CreateVideoUpscaleTaskOutput{TaskID: "task-test", TaskStatus: "PENDING", BusinessCode: "0"}, nil
}

// Poll 返回固定的测试超分任务快照。
func (*testUpscaleClient) Poll(context.Context, string) (models.VideoUpscaleTask, error) {
	return models.VideoUpscaleTask{TaskID: "task-test", TaskStatus: "COMPLETED", BusinessCode: "0"}, nil
}

// Create 忽略测试任务创建记录。
func (*testTaskRepository) Create(
	context.Context,
	models.CreateVideoTaskInput,
	models.CreateVideoTaskOutput,
) error {
	return nil
}

// UpdateTask 忽略测试单任务刷新。
func (*testTaskRepository) UpdateTask(context.Context, models.VideoTask) error {
	return nil
}

// UpdateTasks 忽略测试任务列表刷新。
func (*testTaskRepository) UpdateTasks(context.Context, []models.VideoTask) error {
	return nil
}

// MarkHandled 忽略测试删除状态写入。
func (*testTaskRepository) MarkHandled(context.Context, string, string) error {
	return nil
}

// GetArchive 忽略测试归档状态读取。
func (*testTaskRepository) GetArchive(
	context.Context,
	string,
) (models.VideoArchive, bool, error) {
	return models.VideoArchive{}, false, nil
}

// UpdateArchive 忽略测试归档状态写入。
func (*testTaskRepository) UpdateArchive(
	context.Context,
	string,
	models.VideoArchive,
) (bool, error) {
	return true, nil
}

// TestServerExposesOnlyMiniMaxH3Tools 验证服务只公开六个视频任务工具，不注册 Resource 或 Prompt。
func TestServerExposesOnlyMiniMaxH3Tools(t *testing.T) {
	ctx := context.Background()
	cfg := config.Default()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := New(cfg, &testTaskRepository{}, logger).Build()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("Server.Connect() error = %v", err)
	}
	defer func() {
		if err := serverSession.Close(); err != nil {
			t.Errorf("ServerSession.Close() error = %v", err)
		}
	}()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("Client.Connect() error = %v", err)
	}
	defer func() {
		if err := clientSession.Close(); err != nil {
			t.Errorf("ClientSession.Close() error = %v", err)
		}
	}()

	tools, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}
	expected := map[string]bool{
		"validate_video_task": false,
		"create_video_task":   false,
		"get_video_task":      false,
		"wait_video_task":     false,
		"list_video_tasks":    false,
		"delete_video_task":   false,
	}
	for _, tool := range tools.Tools {
		if _, ok := expected[tool.Name]; !ok {
			t.Fatalf("unexpected tool %q", tool.Name)
		}
		expected[tool.Name] = true
		if tool.Annotations == nil {
			t.Fatalf("tool %q annotations = nil", tool.Name)
		}
	}
	for name, found := range expected {
		if !found {
			t.Fatalf("tool %q was not registered", name)
		}
	}

	validateTool := toolByName(tools.Tools, "validate_video_task")
	if validateTool == nil ||
		!validateTool.Annotations.ReadOnlyHint ||
		validateTool.Annotations.OpenWorldHint == nil ||
		*validateTool.Annotations.OpenWorldHint {
		t.Fatalf("validate annotations = %#v", validateTool)
	}
	createTool := toolByName(tools.Tools, "create_video_task")
	if createTool == nil ||
		createTool.Annotations.ReadOnlyHint ||
		createTool.Annotations.DestructiveHint == nil ||
		*createTool.Annotations.DestructiveHint {
		t.Fatalf("create annotations = %#v", createTool)
	}
	deleteTool := toolByName(tools.Tools, "delete_video_task")
	if deleteTool == nil ||
		deleteTool.Annotations.DestructiveHint == nil ||
		!*deleteTool.Annotations.DestructiveHint {
		t.Fatalf("delete annotations = %#v", deleteTool)
	}

	resources, err := clientSession.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("ListResources() error = %v", err)
	}
	if len(resources.Resources) != 0 {
		t.Fatalf("resources = %#v, want none", resources.Resources)
	}
	prompts, err := clientSession.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("ListPrompts() error = %v", err)
	}
	if len(prompts.Prompts) != 0 {
		t.Fatalf("prompts = %#v, want none", prompts.Prompts)
	}
}

// TestServerHonorsToolSwitch 验证配置可禁用单个工具。
func TestServerHonorsToolSwitch(t *testing.T) {
	ctx := context.Background()
	cfg := config.Default()
	cfg.MCP.Tools.DeleteVideoTask.Enabled = false
	server := New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).Build()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("Server.Connect() error = %v", err)
	}
	defer serverSession.Close()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("Client.Connect() error = %v", err)
	}
	defer clientSession.Close()
	tools, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}
	if toolByName(tools.Tools, "delete_video_task") != nil || len(tools.Tools) != 5 {
		t.Fatalf("tools = %#v, want five tools without delete", tools.Tools)
	}
}

// TestServerExposesTOSWriteToolsWhenEnabled 验证 TOS 启用后新增归档和临时上传 URL 工具。
func TestServerExposesTOSWriteToolsWhenEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	if len(tools) != 10 {
		t.Fatalf("tool count = %d, want 10", len(tools))
	}
	archiveTool := toolByName(tools, "archive_video_task")
	if archiveTool == nil ||
		archiveTool.Annotations.ReadOnlyHint ||
		!archiveTool.Annotations.IdempotentHint ||
		archiveTool.Annotations.DestructiveHint == nil ||
		*archiveTool.Annotations.DestructiveHint ||
		archiveTool.Annotations.OpenWorldHint == nil ||
		!*archiveTool.Annotations.OpenWorldHint {
		t.Fatalf("archive annotations = %#v", archiveTool)
	}
	for _, name := range []string{"get_video_task", "wait_video_task"} {
		tool := toolByName(tools, name)
		if tool == nil || tool.Annotations.ReadOnlyHint || !tool.Annotations.IdempotentHint {
			t.Fatalf("%s annotations = %#v, want idempotent mutating auto-archive", name, tool)
		}
	}
	uploadTool := toolByName(tools, "create_video_upload_url")
	if uploadTool == nil ||
		uploadTool.Annotations.ReadOnlyHint ||
		uploadTool.Annotations.IdempotentHint ||
		uploadTool.Annotations.DestructiveHint == nil ||
		*uploadTool.Annotations.DestructiveHint ||
		uploadTool.Annotations.OpenWorldHint == nil ||
		!*uploadTool.Annotations.OpenWorldHint {
		t.Fatalf("upload annotations = %#v", uploadTool)
	}
	imageUploadTool := toolByName(tools, "create_image_upload_url")
	if imageUploadTool == nil ||
		imageUploadTool.Annotations.ReadOnlyHint ||
		imageUploadTool.Annotations.IdempotentHint ||
		imageUploadTool.Annotations.DestructiveHint == nil ||
		*imageUploadTool.Annotations.DestructiveHint ||
		imageUploadTool.Annotations.OpenWorldHint == nil ||
		!*imageUploadTool.Annotations.OpenWorldHint {
		t.Fatalf("image upload annotations = %#v", imageUploadTool)
	}
	audioUploadTool := toolByName(tools, "create_audio_upload_url")
	if audioUploadTool == nil ||
		audioUploadTool.Annotations.ReadOnlyHint ||
		audioUploadTool.Annotations.IdempotentHint ||
		audioUploadTool.Annotations.DestructiveHint == nil ||
		*audioUploadTool.Annotations.DestructiveHint ||
		audioUploadTool.Annotations.OpenWorldHint == nil ||
		!*audioUploadTool.Annotations.OpenWorldHint {
		t.Fatalf("audio upload annotations = %#v", audioUploadTool)
	}
}

// TestServerKeepsQueriesReadOnlyWhenAutomaticArchiveDisabled 验证只开放显式归档时查询和等待仍保持只读标记。
func TestServerKeepsQueriesReadOnlyWhenAutomaticArchiveDisabled(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	cfg.TOSArchive.ArchiveOnSuccess = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	for _, name := range []string{"get_video_task", "wait_video_task"} {
		tool := toolByName(tools, name)
		if tool == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("%s annotations = %#v, want read-only without auto-archive", name, tool)
		}
	}
}

// TestServerHonorsArchiveToolSwitch 验证 TOS 总开关开启后仍可禁用显式归档工具。
func TestServerHonorsArchiveToolSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	cfg.MCP.Tools.ArchiveVideoTask.Enabled = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	if len(tools) != 9 ||
		toolByName(tools, "archive_video_task") != nil ||
		toolByName(tools, "create_video_upload_url") == nil ||
		toolByName(tools, "create_image_upload_url") == nil ||
		toolByName(tools, "create_audio_upload_url") == nil {
		t.Fatalf("tools = %#v, want upload tools without archive", tools)
	}
}

// TestServerHonorsUploadURLToolSwitch 验证 TOS 总开关开启后仍可禁用临时上传 URL 工具。
func TestServerHonorsUploadURLToolSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	cfg.MCP.Tools.CreateVideoUploadURL.Enabled = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	if len(tools) != 9 ||
		toolByName(tools, "create_video_upload_url") != nil ||
		toolByName(tools, "create_image_upload_url") == nil ||
		toolByName(tools, "create_audio_upload_url") == nil {
		t.Fatalf("tools = %#v, want image upload tool without video upload URL", tools)
	}
}

// TestServerHonorsImageUploadURLToolSwitch 验证 TOS 总开关开启后仍可单独禁用图片上传 URL 工具。
func TestServerHonorsImageUploadURLToolSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	cfg.MCP.Tools.CreateImageUploadURL.Enabled = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	if len(tools) != 9 ||
		toolByName(tools, "create_image_upload_url") != nil ||
		toolByName(tools, "create_video_upload_url") == nil ||
		toolByName(tools, "create_audio_upload_url") == nil {
		t.Fatalf("tools = %#v, want video upload tool without image upload URL", tools)
	}
}

// TestServerHonorsAudioUploadURLToolSwitch 验证 TOS 总开关开启后仍可单独禁用音频上传 URL 工具。
func TestServerHonorsAudioUploadURLToolSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.TOSArchive.Enabled = true
	cfg.MCP.Tools.CreateAudioUploadURL.Enabled = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithVideoArchiveClient(&testVideoArchiveClient{}).
		WithVideoUploadURLSigner(&testVideoUploadURLSigner{}).
		Build())
	if len(tools) != 9 ||
		toolByName(tools, "create_audio_upload_url") != nil ||
		toolByName(tools, "create_video_upload_url") == nil ||
		toolByName(tools, "create_image_upload_url") == nil {
		t.Fatalf("tools = %#v, want video and image upload tools without audio upload URL", tools)
	}
}

// TestServerExposesUpscaleToolsWhenLASEnabled 验证 LAS 启用后新增三个超分工具并保留原有工具。
func TestServerExposesUpscaleToolsWhenLASEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.LAS = config.LASConfig{
		Enabled: true, APIKey: "test", BaseURL: "https://las.example.com/api/v1",
		OutputTOSPath: "tos://bucket/results/", TimeoutSeconds: 5,
	}
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithUpscaleClient(&testUpscaleClient{}).
		WithUpscaleTaskRepository(&testUpscaleTaskRepository{}).
		Build())
	if len(tools) != 9 {
		t.Fatalf("tool count = %d, want 9", len(tools))
	}
	validateTool := toolByName(tools, "validate_video_upscale_task")
	if validateTool == nil ||
		!validateTool.Annotations.ReadOnlyHint ||
		validateTool.Annotations.OpenWorldHint == nil ||
		*validateTool.Annotations.OpenWorldHint {
		t.Fatalf("validate upscale annotations = %#v", validateTool)
	}
	createTool := toolByName(tools, "create_video_upscale_task")
	if createTool == nil ||
		createTool.Annotations.ReadOnlyHint ||
		createTool.Annotations.DestructiveHint == nil ||
		*createTool.Annotations.DestructiveHint {
		t.Fatalf("create upscale annotations = %#v", createTool)
	}
	waitTool := toolByName(tools, "wait_video_upscale_task")
	if waitTool == nil || !waitTool.Annotations.ReadOnlyHint || !waitTool.Annotations.IdempotentHint {
		t.Fatalf("wait upscale annotations = %#v", waitTool)
	}
}

// TestServerHonorsUpscaleToolSwitch 验证 LAS 总开关开启后仍可禁用单个超分工具。
func TestServerHonorsUpscaleToolSwitch(t *testing.T) {
	cfg := config.Default()
	cfg.LAS.Enabled = true
	cfg.MCP.Tools.WaitVideoUpscaleTask.Enabled = false
	tools := listServerTools(t, New(
		cfg,
		&testTaskRepository{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	).
		WithUpscaleClient(&testUpscaleClient{}).
		WithUpscaleTaskRepository(&testUpscaleTaskRepository{}).
		Build())
	if len(tools) != 8 || toolByName(tools, "wait_video_upscale_task") != nil {
		t.Fatalf("tools = %#v, want eight without wait upscale", tools)
	}
}

// listServerTools 连接内存 MCP Transport 并返回服务公开的工具。
func listServerTools(t *testing.T, server *mcp.Server) []*mcp.Tool {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("Server.Connect() error = %v", err)
	}
	t.Cleanup(func() {
		if err := serverSession.Close(); err != nil {
			t.Errorf("ServerSession.Close() error = %v", err)
		}
	})
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("Client.Connect() error = %v", err)
	}
	t.Cleanup(func() {
		if err := clientSession.Close(); err != nil {
			t.Errorf("ClientSession.Close() error = %v", err)
		}
	})
	result, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}
	return result.Tools
}

// toolByName 在工具列表中查找指定名称。
func toolByName(tools []*mcp.Tool, name string) *mcp.Tool {
	for _, tool := range tools {
		if tool.Name == name {
			return tool
		}
	}
	return nil
}
