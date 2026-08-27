// Package config 负责加载并校验 mcp-minimax-h3 的运行配置。
package config

const (
	// TransportStreamableHTTP 表示通过 Streamable HTTP 对外提供 MCP 服务。
	TransportStreamableHTTP = "streamable_http"
)

// Config 保存 mcp-minimax-h3 的完整运行配置。
type Config struct {
	// Server 保存 MCP 服务端身份和客户端说明。
	Server ServerConfig `yaml:"server"`
	// HTTP 保存 Gin Streamable HTTP 的监听和安全配置。
	HTTP HTTPConfig `yaml:"http"`
	// Logging 保存写入标准错误流的日志配置。
	Logging LoggingConfig `yaml:"logging"`
	// MiniMax 保存 MiniMax 开放平台视频生成 API 的连接配置。
	MiniMax MiniMaxConfig `yaml:"minimax"`
	// LAS 保存火山引擎视频超分算子的独立连接和输出目录配置。
	LAS LASConfig `yaml:"las"`
	// TOSArchive 保存视频直传和生成结果归档共用的固定 TOS 配置。
	TOSArchive TOSArchiveConfig `yaml:"tos_archive"`
	// Database 保存 XORM 连接 PostgreSQL 和任务记录策略。
	Database DatabaseConfig `yaml:"database"`
	// Polling 保存异步任务等待工具的轮询边界。
	Polling PollingConfig `yaml:"polling"`
	// MCP 保存对外公开的 MiniMax-H3 工具开关。
	MCP MCPConfig `yaml:"mcp"`
}

// ServerConfig 保存 MCP 协议握手时公开的服务端信息。
type ServerConfig struct {
	// Name 是 MCP 客户端用于识别当前服务的稳定名称。
	Name string `yaml:"name"`
	// Version 是当前 MCP 服务实现版本。
	Version string `yaml:"version"`
	// Instructions 是连接建立后提供给 MCP 客户端的职责说明。
	Instructions string `yaml:"instructions"`
}

// HTTPConfig 保存 Streamable HTTP 的监听和安全配置。
type HTTPConfig struct {
	// Addr 是 HTTP 服务监听地址；对公网暴露时应配合反向代理与 TLS。
	Addr string `yaml:"addr"`
	// Path 是 MCP Streamable HTTP 端点路径。
	Path string `yaml:"path"`
	// Stateless 表示是否使用无状态会话；无状态模式不支持服务端主动请求。
	Stateless bool `yaml:"stateless"`
	// BearerToken 是 HTTP MCP 端点的可选访问令牌；生产环境不应留空。
	BearerToken string `yaml:"bearer_token"`
	// AllowedOrigins 是允许浏览器跨域访问 MCP 端点的完整来源列表；单独的 * 表示允许全部来源。
	AllowedOrigins []string `yaml:"allowed_origins"`
	// ReadHeaderTimeoutSeconds 是读取 HTTP 请求头的超时秒数。
	ReadHeaderTimeoutSeconds int `yaml:"read_header_timeout_seconds"`
	// ShutdownTimeoutSeconds 是收到退出信号后的优雅停机超时秒数。
	ShutdownTimeoutSeconds int `yaml:"shutdown_timeout_seconds"`
}

// LoggingConfig 保存结构化日志的级别与格式。
type LoggingConfig struct {
	// Level 支持 debug、info、warn 和 error。
	Level string `yaml:"level"`
	// Format 支持 text 和 json；日志写入 stderr，便于与业务输出分离。
	Format string `yaml:"format"`
}

// MiniMaxConfig 保存 MiniMax 开放平台视频生成 API 的连接配置。
type MiniMaxConfig struct {
	// APIKey 是 MiniMax API Key；MINIMAX_API_KEY 非空时优先覆盖。
	APIKey string `yaml:"api_key"`
	// BaseURL 是 MiniMax 开放平台 API 基础地址，不包含具体接口路径。
	BaseURL string `yaml:"base_url"`
	// TimeoutSeconds 是每次 MiniMax HTTP API 调用的总超时秒数。
	TimeoutSeconds int `yaml:"timeout_seconds"`
}

// LASConfig 保存火山引擎 LAS 视频超分算子的运行配置。
type LASConfig struct {
	// Enabled 表示是否启用并注册视频超分工具。
	Enabled bool `yaml:"enabled"`
	// APIKey 是独立的 LAS API Key；LAS_API_KEY 非空时优先覆盖。
	APIKey string `yaml:"api_key"`
	// BaseURL 是 LAS Operator API 的基础地址。
	BaseURL string `yaml:"base_url"`
	// OutputTOSPath 是同主账号、同地域且允许 LAS 写入的结果目录。
	OutputTOSPath string `yaml:"output_tos_path"`
	// TimeoutSeconds 是单次 Submit 或 Poll HTTP 请求的超时秒数。
	TimeoutSeconds int `yaml:"timeout_seconds"`
}

// TOSArchiveConfig 保存媒体直传与生成结果归档共用的 TOS 目标、凭证和安全边界。
type TOSArchiveConfig struct {
	// Enabled 表示是否启用媒体临时上传 URL 和生成结果归档能力。
	Enabled bool `yaml:"enabled"`
	// ArchiveOnSuccess 表示查询或等待到成功任务时是否自动尝试首次归档。
	ArchiveOnSuccess bool `yaml:"archive_on_success"`
	// Endpoint 是 TOS 地域访问域名，不包含协议、路径或认证信息。
	Endpoint string `yaml:"endpoint"`
	// Region 是 TOS Bucket 所在地域，必须与 Endpoint 和 Bucket 一致。
	Region string `yaml:"region"`
	// Bucket 是服务端固定写入的 TOS Bucket，MCP 调用方不能覆盖。
	Bucket string `yaml:"bucket"`
	// Prefix 是归档对象键前缀，必须以斜杠结尾且不能包含路径回退段。
	Prefix string `yaml:"prefix"`
	// UploadPrefix 是临时上传 URL 只能写入的对象键前缀，必须以斜杠结尾。
	UploadPrefix string `yaml:"upload_prefix"`
	// ImageUploadPrefix 是图片临时上传 URL 只能写入的对象键前缀，必须以斜杠结尾。
	ImageUploadPrefix string `yaml:"image_upload_prefix"`
	// AudioUploadPrefix 是音频临时上传 URL 只能写入的对象键前缀，必须以斜杠结尾。
	AudioUploadPrefix string `yaml:"audio_upload_prefix"`
	// UploadURLExpiresSeconds 是临时上传 URL 的固定有效秒数，最长七天。
	UploadURLExpiresSeconds int `yaml:"upload_url_expires_seconds"`
	// AccessKey 是 TOS 访问密钥 ID；TOS_ACCESS_KEY 非空时优先覆盖。
	AccessKey string `yaml:"access_key"`
	// SecretKey 是 TOS 访问密钥；TOS_SECRET_KEY 非空时优先覆盖。
	SecretKey string `yaml:"secret_key"`
	// SecurityToken 是使用临时凭证时的可选安全令牌。
	SecurityToken string `yaml:"security_token"`
	// TimeoutSeconds 是一次视频下载和 TOS 上传允许占用的最长秒数。
	TimeoutSeconds int `yaml:"timeout_seconds"`
	// MaxVideoBytes 是直传声明大小和归档流式传输共同允许的最大视频字节数。
	MaxVideoBytes int64 `yaml:"max_video_bytes"`
	// MaxImageBytes 是图片直传声明允许的最大字节数。
	MaxImageBytes int64 `yaml:"max_image_bytes"`
	// MaxAudioBytes 是音频直传声明允许的最大字节数。
	MaxAudioBytes int64 `yaml:"max_audio_bytes"`
}

// DatabaseConfig 保存 XORM PostgreSQL 连接池和任务记录配置。
type DatabaseConfig struct {
	// Driver 是数据库类型；当前任务仓储仅支持 postgres。
	Driver string `yaml:"driver"`
	// Host 是 PostgreSQL 服务地址，不包含端口。
	Host string `yaml:"host"`
	// Port 是 PostgreSQL TCP 端口。
	Port int `yaml:"port"`
	// User 是连接任务记录库的专用数据库用户。
	User string `yaml:"user"`
	// Password 是数据库用户密码；生成连接串时会进行 URL 转义。
	Password string `yaml:"password"`
	// Name 是保存 MiniMax-H3 任务记录的数据库名。
	Name string `yaml:"name"`
	// SSLMode 是 PostgreSQL TLS 校验模式。
	SSLMode string `yaml:"ssl_mode"`
	// DSNOverride 是 MCP_MINIMAX_H3_POSTGRES_DSN 提供的部署覆盖，不从 YAML 读取。
	DSNOverride string `yaml:"-"`
	// MaxOpenConns 是数据库连接池允许的最大打开连接数。
	MaxOpenConns int `yaml:"max_open_conns"`
	// MaxIdleConns 是数据库连接池保留的最大空闲连接数。
	MaxIdleConns int `yaml:"max_idle_conns"`
	// ConnMaxLifetimeSeconds 是单个连接允许复用的最长秒数。
	ConnMaxLifetimeSeconds int `yaml:"conn_max_lifetime_seconds"`
	// ConnectTimeoutSeconds 是启动时连接和迁移数据库的超时秒数。
	ConnectTimeoutSeconds int `yaml:"connect_timeout_seconds"`
	// AutoMigrate 表示启动时是否通过 XORM Sync2 同步任务记录表结构。
	AutoMigrate bool `yaml:"auto_migrate"`
	// StoreRequestPayload 表示是否保存完整创建参数，可能包含提示词、媒体 URL 或 Base64 数据。
	StoreRequestPayload bool `yaml:"store_request_payload"`
}

// PollingConfig 保存 wait_video_task 的受控轮询参数。
type PollingConfig struct {
	// IntervalSeconds 是未显式指定时的轮询间隔秒数。
	IntervalSeconds int `yaml:"interval_seconds"`
	// DefaultWaitSeconds 是未显式指定时的最长等待秒数。
	DefaultWaitSeconds int `yaml:"default_wait_seconds"`
	// MaxWaitSeconds 是单次工具调用允许的最长等待秒数。
	MaxWaitSeconds int `yaml:"max_wait_seconds"`
}
