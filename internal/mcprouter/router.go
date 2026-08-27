// Package mcprouter 提供类似 Gin 路由组的 MCP 能力注册方式。
package mcprouter

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCPRouter 将 Tool、Resource 和 Prompt 的注册入口统一到同一个路由对象。
type MCPRouter struct {
	server *mcp.Server
}

// ToolsGroup 提供支持链式调用的 Tool 注册能力。
type ToolsGroup struct {
	server *mcp.Server
}

// ResourcesGroup 提供支持链式调用的 Resource 注册能力。
type ResourcesGroup struct {
	server *mcp.Server
}

// PromptsGroup 提供支持链式调用的 Prompt 注册能力。
type PromptsGroup struct {
	server *mcp.Server
}

// ToolHandler 保存强类型 Tool Handler 到官方 SDK 的注册动作。
//
// 业务代码应通过 Handle 创建该值，以保留输入输出 Schema 推导和编译期类型检查。
type ToolHandler struct {
	register func(server *mcp.Server, tool *mcp.Tool)
}

// RegisterOption 控制一条 MCP 路由是否参与注册。
type RegisterOption func(*registerOptions)

// registerOptions 保存单条 MCP 路由的注册条件。
type registerOptions struct {
	// enabled 表示当前能力是否参与 MCP 注册。
	enabled bool
	// annotations 保存 Tool 的只读、破坏性、幂等和开放世界提示。
	annotations *mcp.ToolAnnotations
}

// NewMCPRouter 创建基于官方 MCP Server 的路由注册器。
func NewMCPRouter(server *mcp.Server) *MCPRouter {
	if server == nil {
		panic("mcprouter: MCP Server 不能为空")
	}
	return &MCPRouter{server: server}
}

// NewToolsGroup 创建 Tool 路由组。
func (r *MCPRouter) NewToolsGroup() *ToolsGroup {
	return &ToolsGroup{server: r.server}
}

// NewResourcesGroup 创建 Resource 路由组。
func (r *MCPRouter) NewResourcesGroup() *ResourcesGroup {
	return &ResourcesGroup{server: r.server}
}

// NewPromptsGroup 创建 Prompt 路由组。
func (r *MCPRouter) NewPromptsGroup() *PromptsGroup {
	return &PromptsGroup{server: r.server}
}

// Handle 将强类型 Tool Handler 转换为可被 ToolsGroup 注册的处理器。
//
// Go 不支持为普通方法单独声明类型参数，因此使用泛型辅助函数保留官方 SDK 的
// 输入解码、JSON Schema 推导、参数校验和结构化输出能力。
func Handle[Input, Output any](handler mcp.ToolHandlerFor[Input, Output]) ToolHandler {
	if handler == nil {
		panic("mcprouter: Tool Handler 不能为空")
	}
	return ToolHandler{
		register: func(server *mcp.Server, tool *mcp.Tool) {
			mcp.AddTool(server, tool, handler)
		},
	}
}

// Enabled 根据配置决定是否注册当前能力；默认不传该选项时会注册。
func Enabled(enabled bool) RegisterOption {
	return func(options *registerOptions) {
		options.enabled = enabled
	}
}

// ToolAnnotations 为 Tool 设置 MCP 协议定义的行为提示。
func ToolAnnotations(annotations mcp.ToolAnnotations) RegisterOption {
	return func(options *registerOptions) {
		options.annotations = &annotations
	}
}

// Register 注册 Tool，并返回当前路由组以继续链式注册。
func (g *ToolsGroup) Register(
	name string,
	description string,
	handler ToolHandler,
	options ...RegisterOption,
) *ToolsGroup {
	resolved := resolveOptions(options)
	if !resolved.enabled {
		return g
	}
	if handler.register == nil {
		panic("mcprouter: Tool Handler 不能为空")
	}
	handler.register(g.server, &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: resolved.annotations,
	})
	return g
}

// Register 注册 Resource，并返回当前路由组以继续链式注册。
func (g *ResourcesGroup) Register(
	resource *mcp.Resource,
	handler mcp.ResourceHandler,
	options ...RegisterOption,
) *ResourcesGroup {
	if !shouldRegister(options) {
		return g
	}
	if resource == nil {
		panic("mcprouter: Resource 定义不能为空")
	}
	if handler == nil {
		panic("mcprouter: Resource Handler 不能为空")
	}
	g.server.AddResource(resource, handler)
	return g
}

// Register 注册 Prompt，并返回当前路由组以继续链式注册。
func (g *PromptsGroup) Register(
	prompt *mcp.Prompt,
	handler mcp.PromptHandler,
	options ...RegisterOption,
) *PromptsGroup {
	if !shouldRegister(options) {
		return g
	}
	if prompt == nil {
		panic("mcprouter: Prompt 定义不能为空")
	}
	if handler == nil {
		panic("mcprouter: Prompt Handler 不能为空")
	}
	g.server.AddPrompt(prompt, handler)
	return g
}

// shouldRegister 解析注册选项，默认启用能力。
func shouldRegister(options []RegisterOption) bool {
	return resolveOptions(options).enabled
}

// resolveOptions 解析单条能力的全部注册选项。
func resolveOptions(options []RegisterOption) registerOptions {
	resolved := registerOptions{enabled: true}
	for _, option := range options {
		if option != nil {
			option(&resolved)
		}
	}
	return resolved
}
