package mcprouter

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// testToolInput 是 Router 测试使用的 Tool 输入。
type testToolInput struct {
	Text string `json:"text"`
}

// testToolOutput 是 Router 测试使用的 Tool 输出。
type testToolOutput struct {
	Text string `json:"text"`
}

// TestGroupsRegisterEnabledRoutes 验证各路由组支持链式注册并跳过禁用能力。
func TestGroupsRegisterEnabledRoutes(t *testing.T) {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "router-test", Version: "test"}, nil)
	router := NewMCPRouter(server)

	router.NewToolsGroup().
		Register("enabled_tool", "已启用 Tool。", Handle(testToolHandler)).
		Register("disabled_tool", "已禁用 Tool。", Handle(testToolHandler), Enabled(false))

	router.NewResourcesGroup().
		Register(
			&mcp.Resource{Name: "enabled_resource", URI: "test://enabled"},
			testResourceHandler,
		).
		Register(
			&mcp.Resource{Name: "disabled_resource", URI: "test://disabled"},
			testResourceHandler,
			Enabled(false),
		)

	router.NewPromptsGroup().
		Register(
			&mcp.Prompt{Name: "enabled_prompt"},
			testPromptHandler,
		).
		Register(
			&mcp.Prompt{Name: "disabled_prompt"},
			testPromptHandler,
			Enabled(false),
		)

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

	client := mcp.NewClient(&mcp.Implementation{Name: "router-test-client", Version: "test"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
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
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "enabled_tool" {
		t.Fatalf("ListTools() = %#v, want enabled_tool only", tools.Tools)
	}

	resources, err := clientSession.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("ListResources() error = %v", err)
	}
	if len(resources.Resources) != 1 || resources.Resources[0].Name != "enabled_resource" {
		t.Fatalf("ListResources() = %#v, want enabled_resource only", resources.Resources)
	}

	prompts, err := clientSession.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("ListPrompts() error = %v", err)
	}
	if len(prompts.Prompts) != 1 || prompts.Prompts[0].Name != "enabled_prompt" {
		t.Fatalf("ListPrompts() = %#v, want enabled_prompt only", prompts.Prompts)
	}
}

// testToolHandler 原样返回 Router 测试输入。
func testToolHandler(
	_ context.Context,
	_ *mcp.CallToolRequest,
	input testToolInput,
) (*mcp.CallToolResult, testToolOutput, error) {
	return nil, testToolOutput{Text: input.Text}, nil
}

// testResourceHandler 返回固定 Router 测试资源。
func testResourceHandler(
	_ context.Context,
	request *mcp.ReadResourceRequest,
) (*mcp.ReadResourceResult, error) {
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{URI: request.Params.URI, Text: "ok"},
		},
	}, nil
}

// testPromptHandler 返回固定 Router 测试 Prompt。
func testPromptHandler(
	_ context.Context,
	_ *mcp.GetPromptRequest,
) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Messages: []*mcp.PromptMessage{
			{Role: "user", Content: &mcp.TextContent{Text: "ok"}},
		},
	}, nil
}
