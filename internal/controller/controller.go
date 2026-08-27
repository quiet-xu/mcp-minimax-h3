// Package controller 将强类型 MCP 工具请求转发给视频任务业务服务。
package controller

import (
	"context"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/mcprouter"
	"mcp-minimax-h3/internal/models"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// videoService 描述 Controller 依赖的视频任务业务能力。
type videoService interface {
	// ValidateVideoTask 执行无副作用创建请求预检。
	ValidateVideoTask(context.Context, models.ValidateVideoTaskInput) (models.ValidateVideoTaskOutput, error)
	// CreateVideoTask 创建视频生成任务。
	CreateVideoTask(context.Context, models.CreateVideoTaskInput) (models.CreateVideoTaskOutput, error)
	// GetVideoTask 查询单个视频生成任务。
	GetVideoTask(context.Context, models.GetVideoTaskInput) (models.VideoTask, error)
	// WaitVideoTask 有界等待单个视频生成任务。
	WaitVideoTask(context.Context, models.WaitVideoTaskInput) (models.WaitVideoTaskOutput, error)
	// ListVideoTasks 分页查询视频生成任务。
	ListVideoTasks(context.Context, models.ListVideoTasksInput) (models.ListVideoTasksOutput, error)
	// DeleteVideoTask 取消排队任务或删除历史任务。
	DeleteVideoTask(context.Context, models.DeleteVideoTaskInput) (models.DeleteVideoTaskOutput, error)
	// ArchiveVideoTask 把成功生成的视频显式归档到固定 TOS 位置。
	ArchiveVideoTask(context.Context, models.ArchiveVideoTaskInput) (models.ArchiveVideoTaskOutput, error)
}

// videoUpscaleService 描述 Controller 依赖的 LAS 视频超分业务能力。
type videoUpscaleService interface {
	// ValidateVideoUpscaleTask 执行无副作用的视频超分请求预检。
	ValidateVideoUpscaleTask(context.Context, models.VideoUpscaleTaskInput) (models.ValidateVideoUpscaleTaskOutput, error)
	// CreateVideoUpscaleTask 创建可能计费的 LAS 视频超分任务。
	CreateVideoUpscaleTask(context.Context, models.VideoUpscaleTaskInput) (models.CreateVideoUpscaleTaskOutput, error)
	// WaitVideoUpscaleTask 有界等待 LAS 视频超分任务。
	WaitVideoUpscaleTask(context.Context, models.WaitVideoUpscaleTaskInput) (models.WaitVideoUpscaleTaskOutput, error)
}

// videoUploadURLService 描述 Controller 依赖的 TOS 媒体临时上传权限能力。
type videoUploadURLService interface {
	// CreateVideoUploadURL 为一个受限随机对象生成短期 PUT 地址。
	CreateVideoUploadURL(context.Context, models.CreateVideoUploadURLInput) (models.CreateVideoUploadURLOutput, error)
	// CreateImageUploadURL 为一个受限随机图片对象生成短期 PUT 地址。
	CreateImageUploadURL(context.Context, models.CreateImageUploadURLInput) (models.CreateImageUploadURLOutput, error)
	// CreateAudioUploadURL 为一个受限随机音频对象生成短期 PUT 地址。
	CreateAudioUploadURL(context.Context, models.CreateAudioUploadURLInput) (models.CreateAudioUploadURLOutput, error)
}

// MCPController 负责注册和转发 MiniMax-H3 视频任务工具。
type MCPController struct {
	// cfg 保存各工具的启停开关。
	cfg config.MCPConfig
	// service 承载请求预检和官方任务生命周期编排。
	service videoService
	// upscaleService 承载 LAS 视频超分预检、创建和等待编排。
	upscaleService videoUpscaleService
	// uploadURLService 承载受限 TOS 视频、图片和音频上传地址创建。
	uploadURLService videoUploadURLService
	// lasEnabled 控制是否注册依赖独立 LAS 凭证的三个工具。
	lasEnabled bool
	// tosEnabled 控制是否注册依赖 TOS 凭证的直传和归档工具。
	tosEnabled bool
	// tosAutoArchiveEnabled 表示查询和等待成功任务时可能写入 TOS。
	tosAutoArchiveEnabled bool
}

// NewMCPController 创建 MiniMax-H3 MCP Controller。
func NewMCPController(
	cfg config.MCPConfig,
	service videoService,
	upscaleService videoUpscaleService,
	uploadURLService videoUploadURLService,
	lasEnabled bool,
	tosEnabled bool,
	tosAutoArchiveEnabled bool,
) *MCPController {
	if service == nil {
		panic("controller: VideoService 不能为空")
	}
	if lasEnabled && upscaleService == nil {
		panic("controller: LAS 启用时 VideoUpscaleService 不能为空")
	}
	if tosEnabled && uploadURLService == nil {
		panic("controller: TOS 启用时 VideoUploadURLService 不能为空")
	}
	return &MCPController{
		cfg:                   cfg,
		service:               service,
		upscaleService:        upscaleService,
		uploadURLService:      uploadURLService,
		lasEnabled:            lasEnabled,
		tosEnabled:            tosEnabled,
		tosAutoArchiveEnabled: tosAutoArchiveEnabled,
	}
}

// RegisterRoutes 向 MCP Router 注册视频生成工具和启用后的 TOS 直传、归档、LAS 超分工具。
func (c *MCPController) RegisterRoutes(router *mcprouter.MCPRouter) {
	openWorld := true
	closedWorld := false
	nonDestructive := false
	destructive := true
	queryReadOnly := !c.tosAutoArchiveEnabled

	router.NewToolsGroup().
		Register(
			"validate_video_task",
			"在本地预检 MiniMax-H3 V2 创建请求；检查必填提示词、768P/2K、4 至 15 秒、宽高比、场景互斥和媒体数量，不访问 MiniMax、不创建任务、不产生费用。",
			mcprouter.Handle(c.ValidateVideoTask),
			mcprouter.Enabled(c.cfg.Tools.ValidateVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "预检 MiniMax-H3 视频任务",
				ReadOnlyHint:   true,
				OpenWorldHint:  &closedWorld,
				IdempotentHint: true,
			}),
		).
		Register(
			"create_video_task",
			"预检后通过 MiniMax POST /v2/video_generation 创建 MiniMax-H3 视频任务；支持文生、首尾帧图生和多模态参考生视频，调用可能产生费用且不会自动重试，recorded 表示 PostgreSQL 记录是否成功。",
			mcprouter.Handle(c.CreateVideoTask),
			mcprouter.Enabled(c.cfg.Tools.CreateVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "创建 MiniMax-H3 视频任务",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"get_video_task",
			"通过 MiniMax V2 API 查询最近七天内一个 H3 任务的最新状态、产物、错误和用量；配置自动归档时，首次成功查询可能幂等写入固定 TOS 对象。",
			mcprouter.Handle(c.GetVideoTask),
			mcprouter.Enabled(c.cfg.Tools.GetVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "查询 MiniMax-H3 视频任务",
				ReadOnlyHint:   queryReadOnly,
				OpenWorldHint:  &openWorld,
				IdempotentHint: true,
			}),
		).
		Register(
			"wait_video_task",
			"在受控时间内轮询 MiniMax 任务；终态立即返回，超时返回最后快照且不在后台继续运行；配置自动归档时，成功终态可能幂等写入固定 TOS 对象。",
			mcprouter.Handle(c.WaitVideoTask),
			mcprouter.Enabled(c.cfg.Tools.WaitVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "等待 MiniMax-H3 视频任务",
				ReadOnlyHint:   queryReadOnly,
				OpenWorldHint:  &openWorld,
				IdempotentHint: true,
			}),
		).
		Register(
			"list_video_tasks",
			"通过 MiniMax V2 API 分页列出最近七天 H3 共享任务，并按状态、任务 ID、模型和任务类型过滤。",
			mcprouter.Handle(c.ListVideoTasks),
			mcprouter.Enabled(c.cfg.Tools.ListVideoTasks.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "列出 MiniMax-H3 视频任务",
				ReadOnlyHint:   true,
				OpenWorldHint:  &openWorld,
				IdempotentHint: true,
			}),
		).
		Register(
			"delete_video_task",
			"通过 MiniMax V2 API 取消 queued 任务，或删除 succeeded、failed 任务记录；running 和 cancelled 不可操作，recorded 表示本地状态是否同步。",
			mcprouter.Handle(c.DeleteVideoTask),
			mcprouter.Enabled(c.cfg.Tools.DeleteVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "取消或删除 MiniMax-H3 视频任务",
				DestructiveHint: &destructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"create_video_upload_url",
			"使用官方 TOS SDK 为服务端固定目录下的随机视频对象生成短期 PUT 地址；调用方必须按返回的 method 和 headers 上传，成功后可直接使用返回的 tos:// 地址。",
			mcprouter.Handle(c.CreateVideoUploadURL),
			mcprouter.Enabled(c.tosEnabled && c.cfg.Tools.CreateVideoUploadURL.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "创建 TOS 视频临时上传地址",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"create_image_upload_url",
			"使用官方 TOS SDK 为服务端固定目录下的随机图片对象生成短期 PUT 地址；支持 MiniMax-H3 接受的 JPEG、PNG、WebP、HEIC 和 HEIF，调用方必须按返回的 method 和 headers 上传，成功后返回永久 tos:// 与稳定 HTTPS 对象地址。",
			mcprouter.Handle(c.CreateImageUploadURL),
			mcprouter.Enabled(c.tosEnabled && c.cfg.Tools.CreateImageUploadURL.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "创建 TOS 图片临时上传地址",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"create_audio_upload_url",
			"使用官方 TOS SDK 为服务端固定目录下的随机音频对象生成短期 PUT 地址；支持 MP3 和 WAV，调用方必须按返回的 method 和 headers 上传，成功后返回永久 tos:// 与稳定 HTTPS 对象地址；MiniMax-H3 中应以 reference_audio 搭配提示词使用。",
			mcprouter.Handle(c.CreateAudioUploadURL),
			mcprouter.Enabled(c.tosEnabled && c.cfg.Tools.CreateAudioUploadURL.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "创建 TOS 音频临时上传地址",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"archive_video_task",
			"重新查询一个 succeeded MiniMax 任务，并把临时视频幂等归档到服务端固定的 TOS 目录；重复调用复用同一对象，recorded 表示归档状态是否写入 PostgreSQL。",
			mcprouter.Handle(c.ArchiveVideoTask),
			mcprouter.Enabled(c.tosEnabled && c.cfg.Tools.ArchiveVideoTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "归档 MiniMax-H3 视频到 TOS",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
				IdempotentHint:  true,
			}),
		).
		Register(
			"validate_video_upscale_task",
			"在本地预检 LAS 视频超分请求；只接受 HTTP(S) 或 TOS 视频地址以及 1080p、4k，不访问 LAS、不创建任务、不产生费用。",
			mcprouter.Handle(c.ValidateVideoUpscaleTask),
			mcprouter.Enabled(c.lasEnabled && c.cfg.Tools.ValidateVideoUpscaleTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "预检视频超分任务",
				ReadOnlyHint:   true,
				OpenWorldHint:  &closedWorld,
				IdempotentHint: true,
			}),
		).
		Register(
			"create_video_upscale_task",
			"预检后通过火山引擎 LAS 提交视频超分任务；输出目录由服务端固定，调用可能产生费用且不会自动重试，recorded 表示 PostgreSQL 记录是否成功。",
			mcprouter.Handle(c.CreateVideoUpscaleTask),
			mcprouter.Enabled(c.lasEnabled && c.cfg.Tools.CreateVideoUpscaleTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:           "创建视频超分任务",
				DestructiveHint: &nonDestructive,
				OpenWorldHint:   &openWorld,
			}),
		).
		Register(
			"wait_video_upscale_task",
			"立即查询并在受控时间内轮询 LAS 视频超分任务；完成时返回下载地址和 TOS 地址，超时返回最后快照且不会在后台继续运行。",
			mcprouter.Handle(c.WaitVideoUpscaleTask),
			mcprouter.Enabled(c.lasEnabled && c.cfg.Tools.WaitVideoUpscaleTask.Enabled),
			mcprouter.ToolAnnotations(mcp.ToolAnnotations{
				Title:          "等待视频超分任务",
				ReadOnlyHint:   true,
				OpenWorldHint:  &openWorld,
				IdempotentHint: true,
			}),
		)
}

// ValidateVideoTask 将预检工具请求转发给业务服务。
func (c *MCPController) ValidateVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.ValidateVideoTaskInput,
) (*mcp.CallToolResult, models.ValidateVideoTaskOutput, error) {
	output, err := c.service.ValidateVideoTask(ctx, input)
	return nil, output, err
}

// CreateVideoTask 将创建工具请求转发给业务服务。
func (c *MCPController) CreateVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.CreateVideoTaskInput,
) (*mcp.CallToolResult, models.CreateVideoTaskOutput, error) {
	output, err := c.service.CreateVideoTask(ctx, input)
	return nil, output, err
}

// GetVideoTask 将单任务查询请求转发给业务服务。
func (c *MCPController) GetVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.GetVideoTaskInput,
) (*mcp.CallToolResult, models.VideoTask, error) {
	output, err := c.service.GetVideoTask(ctx, input)
	return nil, output, err
}

// WaitVideoTask 将有界等待请求转发给业务服务。
func (c *MCPController) WaitVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.WaitVideoTaskInput,
) (*mcp.CallToolResult, models.WaitVideoTaskOutput, error) {
	output, err := c.service.WaitVideoTask(ctx, input)
	return nil, output, err
}

// ListVideoTasks 将任务列表请求转发给业务服务。
func (c *MCPController) ListVideoTasks(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.ListVideoTasksInput,
) (*mcp.CallToolResult, models.ListVideoTasksOutput, error) {
	output, err := c.service.ListVideoTasks(ctx, input)
	return nil, output, err
}

// DeleteVideoTask 将取消或删除请求转发给业务服务。
func (c *MCPController) DeleteVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.DeleteVideoTaskInput,
) (*mcp.CallToolResult, models.DeleteVideoTaskOutput, error) {
	output, err := c.service.DeleteVideoTask(ctx, input)
	return nil, output, err
}

// ArchiveVideoTask 将显式视频归档请求转发给业务服务。
func (c *MCPController) ArchiveVideoTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.ArchiveVideoTaskInput,
) (*mcp.CallToolResult, models.ArchiveVideoTaskOutput, error) {
	output, err := c.service.ArchiveVideoTask(ctx, input)
	return nil, output, err
}

// CreateVideoUploadURL 将临时视频上传地址请求转发给 TOS 业务服务。
func (c *MCPController) CreateVideoUploadURL(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.CreateVideoUploadURLInput,
) (*mcp.CallToolResult, models.CreateVideoUploadURLOutput, error) {
	output, err := c.uploadURLService.CreateVideoUploadURL(ctx, input)
	return nil, output, err
}

// CreateImageUploadURL 将临时图片上传地址请求转发给 TOS 业务服务。
func (c *MCPController) CreateImageUploadURL(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.CreateImageUploadURLInput,
) (*mcp.CallToolResult, models.CreateImageUploadURLOutput, error) {
	output, err := c.uploadURLService.CreateImageUploadURL(ctx, input)
	return nil, output, err
}

// CreateAudioUploadURL 将临时音频上传地址请求转发给 TOS 业务服务。
func (c *MCPController) CreateAudioUploadURL(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.CreateAudioUploadURLInput,
) (*mcp.CallToolResult, models.CreateAudioUploadURLOutput, error) {
	output, err := c.uploadURLService.CreateAudioUploadURL(ctx, input)
	return nil, output, err
}

// ValidateVideoUpscaleTask 将视频超分预检请求转发给 LAS 业务服务。
func (c *MCPController) ValidateVideoUpscaleTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.VideoUpscaleTaskInput,
) (*mcp.CallToolResult, models.ValidateVideoUpscaleTaskOutput, error) {
	output, err := c.upscaleService.ValidateVideoUpscaleTask(ctx, input)
	return nil, output, err
}

// CreateVideoUpscaleTask 将视频超分创建请求转发给 LAS 业务服务。
func (c *MCPController) CreateVideoUpscaleTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.VideoUpscaleTaskInput,
) (*mcp.CallToolResult, models.CreateVideoUpscaleTaskOutput, error) {
	output, err := c.upscaleService.CreateVideoUpscaleTask(ctx, input)
	return nil, output, err
}

// WaitVideoUpscaleTask 将视频超分等待请求转发给 LAS 业务服务。
func (c *MCPController) WaitVideoUpscaleTask(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input models.WaitVideoUpscaleTaskInput,
) (*mcp.CallToolResult, models.WaitVideoUpscaleTaskOutput, error) {
	output, err := c.upscaleService.WaitVideoUpscaleTask(ctx, input)
	return nil, output, err
}
