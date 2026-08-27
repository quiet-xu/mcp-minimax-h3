package config

// Default 返回 MiniMax-H3 MCP 的默认运行配置。
func Default() Config {
	return Config{
		Server: ServerConfig{
			Name:    "mcp-minimax-h3",
			Version: "0.1.0",
			Instructions: "通过 MiniMax 开放平台 V2 API 预检、创建、查询、等待、列出和取消或删除 MiniMax-H3 视频生成任务。" +
				"配置启用 TOS 归档后，可在成功任务查询时自动保存视频，或显式补归档并返回永久 tos:// 地址。" +
				"同一 TOS 配置还可签发受限 PUT 地址，让调用方直接上传视频、图片或音频；图片和音频工具同时返回永久 tos:// 与稳定 HTTPS 对象地址。" +
				"配置启用 LAS 后，还可预检、创建和等待 1080p 或 4K 视频超分任务。" +
				"创建任务仅使用 MiniMax-H3，支持文生视频、首尾帧图生视频和多模态参考生视频，并遵守 768P/2K、4 至 15 秒与场景宽高比约束。" +
				"任务生命周期同步到 PostgreSQL，创建、删除和归档结果中的 recorded 表示本次记录是否成功。" +
				"服务不负责改写提示词或替调用方选择生成参数。",
		},
		HTTP: HTTPConfig{
			Addr:      "127.0.0.1:8082",
			Path:      "/mcp",
			Stateless: true,
			AllowedOrigins: []string{
				"http://127.0.0.1:8082",
				"http://localhost:8082",
			},
			ReadHeaderTimeoutSeconds: 5,
			ShutdownTimeoutSeconds:   10,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
		MiniMax: MiniMaxConfig{
			BaseURL:        "https://api.minimaxi.com",
			TimeoutSeconds: 600,
		},
		LAS: LASConfig{
			Enabled:        false,
			BaseURL:        "https://operator.las.cn-beijing.volces.com/api/v1",
			TimeoutSeconds: 60,
		},
		TOSArchive: TOSArchiveConfig{
			Enabled:                 false,
			ArchiveOnSuccess:        true,
			Endpoint:                "tos-cn-beijing.volces.com",
			Region:                  "cn-beijing",
			Prefix:                  "minimax-h3/archive/",
			UploadPrefix:            "minimax-h3/uploads/",
			ImageUploadPrefix:       "minimax-h3/images/",
			AudioUploadPrefix:       "minimax-h3/audio/",
			UploadURLExpiresSeconds: 3600,
			TimeoutSeconds:          600,
			MaxVideoBytes:           50 << 20,
			MaxImageBytes:           30 << 20,
			MaxAudioBytes:           15 << 20,
		},
		Database: DatabaseConfig{
			Driver:                 "postgres",
			Host:                   "127.0.0.1",
			Port:                   5432,
			User:                   "postgres",
			Name:                   "minimax_h3",
			SSLMode:                "disable",
			MaxOpenConns:           20,
			MaxIdleConns:           5,
			ConnMaxLifetimeSeconds: 1800,
			ConnectTimeoutSeconds:  10,
			AutoMigrate:            true,
			StoreRequestPayload:    false,
		},
		Polling: PollingConfig{
			IntervalSeconds:    10,
			DefaultWaitSeconds: 30,
			MaxWaitSeconds:     60,
		},
		MCP: DefaultMCPConfig(),
	}
}
