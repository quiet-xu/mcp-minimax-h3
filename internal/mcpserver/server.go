// Package mcpserver 创建并装配 MiniMax-H3 MCP Server。
package mcpserver

import (
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-minimax-h3/internal/client"
	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/controller"
	"mcp-minimax-h3/internal/mcprouter"
	"mcp-minimax-h3/internal/repository"
	"mcp-minimax-h3/internal/service"
)

// Server 负责装配 MCP SDK、视频生成依赖和启用后的 TOS 媒体直传、归档、LAS 视频超分依赖。
type Server struct {
	// cfg 保存协议、轮询和 MiniMax 依赖装配配置。
	cfg config.Config
	// videoClient 允许测试覆盖默认的 MiniMax HTTP API 适配器。
	videoClient client.VideoClient
	// taskRepository 保存任务创建和后续状态快照。
	taskRepository repository.TaskRepository
	// videoArchiveClient 允许测试覆盖默认的官方 TOS 归档适配器。
	videoArchiveClient client.VideoArchiveClient
	// videoUploadURLSigner 允许测试覆盖默认的官方 TOS 媒体上传 URL 签名器。
	videoUploadURLSigner client.VideoUploadURLSigner
	// upscaleClient 允许测试覆盖默认的 LAS HTTP Client。
	upscaleClient client.UpscaleClient
	// upscaleTaskRepository 保存 LAS 超分任务创建和 Poll 快照。
	upscaleTaskRepository repository.UpscaleTaskRepository
	// log 传递给 MCP SDK 和业务服务。
	log *slog.Logger
}

// New 创建 MCP Server 装配器。
func New(
	cfg config.Config,
	taskRepository repository.TaskRepository,
	logger *slog.Logger,
) *Server {
	if taskRepository == nil {
		panic("mcpserver: TaskRepository 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{cfg: cfg, taskRepository: taskRepository, log: logger}
}

// WithVideoClient 覆盖默认视频任务 Client，供测试隔离真实 MiniMax 服务。
func (s *Server) WithVideoClient(videoClient client.VideoClient) *Server {
	s.videoClient = videoClient
	return s
}

// WithVideoArchiveClient 覆盖默认 TOS 视频归档 Client，供测试隔离真实下载和对象写入。
func (s *Server) WithVideoArchiveClient(videoArchiveClient client.VideoArchiveClient) *Server {
	s.videoArchiveClient = videoArchiveClient
	return s
}

// WithVideoUploadURLSigner 覆盖默认 TOS 媒体上传 URL 签名器，供测试隔离真实凭证。
func (s *Server) WithVideoUploadURLSigner(videoUploadURLSigner client.VideoUploadURLSigner) *Server {
	s.videoUploadURLSigner = videoUploadURLSigner
	return s
}

// WithUpscaleClient 覆盖默认 LAS 视频超分 Client，供测试隔离真实网络请求。
func (s *Server) WithUpscaleClient(upscaleClient client.UpscaleClient) *Server {
	s.upscaleClient = upscaleClient
	return s
}

// WithUpscaleTaskRepository 设置 LAS 超分任务仓储；LAS 启用时不能为空。
func (s *Server) WithUpscaleTaskRepository(
	upscaleTaskRepository repository.UpscaleTaskRepository,
) *Server {
	s.upscaleTaskRepository = upscaleTaskRepository
	return s
}

// Build 创建并返回官方 MCP Server，可选能力关闭时保持原有六个视频生成工具。
func (s *Server) Build() *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    s.cfg.Server.Name,
			Version: s.cfg.Server.Version,
		},
		&mcp.ServerOptions{
			Instructions: s.cfg.Server.Instructions,
			Logger:       s.log,
		},
	)

	videoClient := s.videoClient
	if videoClient == nil {
		videoClient = client.NewVideoClient(s.cfg.MiniMax)
	}
	videoService := service.NewVideoService(
		s.cfg.Polling,
		videoClient,
		s.taskRepository,
		s.log,
	)
	if s.cfg.TOSArchive.Enabled {
		videoArchiveClient := s.videoArchiveClient
		if videoArchiveClient == nil {
			videoArchiveClient = client.NewVideoArchiveClient(s.cfg.TOSArchive)
		}
		videoService.WithVideoArchive(s.cfg.TOSArchive, videoArchiveClient)
	}
	var videoUploadURLService *service.VideoUploadURLService
	if s.cfg.TOSArchive.Enabled {
		videoUploadURLSigner := s.videoUploadURLSigner
		if videoUploadURLSigner == nil {
			videoUploadURLSigner = client.NewVideoUploadURLSigner(s.cfg.TOSArchive)
		}
		videoUploadURLService = service.NewVideoUploadURLService(
			s.cfg.TOSArchive,
			videoUploadURLSigner,
			s.log,
		)
	}
	var upscaleService *service.VideoUpscaleService
	if s.cfg.LAS.Enabled {
		if s.upscaleTaskRepository == nil {
			panic("mcpserver: LAS 启用时 UpscaleTaskRepository 不能为空")
		}
		upscaleClient := s.upscaleClient
		if upscaleClient == nil {
			upscaleClient = client.NewUpscaleClient(s.cfg.LAS)
		}
		upscaleService = service.NewVideoUpscaleService(
			s.cfg.LAS,
			s.cfg.Polling,
			upscaleClient,
			s.upscaleTaskRepository,
			s.log,
		)
	}
	mcpController := controller.NewMCPController(
		s.cfg.MCP,
		videoService,
		upscaleService,
		videoUploadURLService,
		s.cfg.LAS.Enabled,
		s.cfg.TOSArchive.Enabled,
		s.cfg.TOSArchive.Enabled && s.cfg.TOSArchive.ArchiveOnSuccess,
	)
	mcpController.RegisterRoutes(mcprouter.NewMCPRouter(server))
	return server
}
