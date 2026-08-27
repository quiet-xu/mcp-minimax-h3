package config

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadMissingFileUsesDefaults 验证配置文件不存在时使用完整默认配置。
func TestLoadMissingFileUsesDefaults(t *testing.T) {
	setRequiredEnvironment(t)
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8082" {
		t.Fatalf("HTTP.Addr = %q, want 127.0.0.1:8082", cfg.HTTP.Addr)
	}
	if cfg.Server.Name != "mcp-minimax-h3" {
		t.Fatalf("Server.Name = %q, want mcp-minimax-h3", cfg.Server.Name)
	}
	if cfg.MiniMax.BaseURL != "https://api.minimaxi.com" ||
		cfg.MiniMax.APIKey != "test-key" {
		t.Fatalf("Ark defaults = %#v", cfg.MiniMax)
	}
	if !allToolsEnabled(cfg.MCP.Tools) {
		t.Fatal("MiniMax-H3 MCP tools are not enabled by default")
	}
}

// TestLoadReadsYAMLAndEnvironment 验证 YAML 加载和环境变量覆盖顺序。
func TestLoadReadsYAMLAndEnvironment(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("MCP_MINIMAX_H3_SERVER_NAME", "from-env")
	t.Setenv("MCP_MINIMAX_H3_HTTP_ALLOWED_ORIGINS", "https://one.example, https://two.example")
	t.Setenv("MCP_MINIMAX_H3_API_BASE_URL", "https://ark.example.com/api/v3")
	t.Setenv("MINIMAX_API_KEY", "from-env-key")
	t.Setenv(
		"MCP_MINIMAX_H3_POSTGRES_DSN",
		"postgres://minimax_h3:secret@database.example.com:5432/minimax_h3?sslmode=require",
	)
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte(`
server:
  name: from-yaml
http:
  addr: "127.0.0.1:9090"
minimax:
  api_key: "from-yaml-key"
database:
  driver: "postgres"
  host: "yaml.example.com"
  port: 5433
  user: "yaml-user"
  password: "yaml-secret"
  name: "yaml-database"
  ssl_mode: "require"
mcp:
  tools:
    create_video_task:
      enabled: false
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Server.Name != "from-env" {
		t.Fatalf("Server.Name = %q, want from-env", cfg.Server.Name)
	}
	if cfg.HTTP.Addr != "127.0.0.1:9090" {
		t.Fatalf("HTTP.Addr = %q, want 127.0.0.1:9090", cfg.HTTP.Addr)
	}
	if cfg.MCP.Tools.CreateVideoTask.Enabled {
		t.Fatal("MCP.Tools.CreateVideoTask.Enabled = true, want false")
	}
	if len(cfg.HTTP.AllowedOrigins) != 2 || cfg.HTTP.AllowedOrigins[1] != "https://two.example" {
		t.Fatalf("HTTP.AllowedOrigins = %#v, want two environment origins", cfg.HTTP.AllowedOrigins)
	}
	if cfg.MiniMax.BaseURL != "https://ark.example.com/api/v3" {
		t.Fatalf("Ark.BaseURL = %q, want environment value", cfg.MiniMax.BaseURL)
	}
	if cfg.MiniMax.APIKey != "from-env-key" {
		t.Fatalf("Ark.APIKey = %q, want environment value", cfg.MiniMax.APIKey)
	}
	if cfg.Database.DSNOverride != "postgres://minimax_h3:secret@database.example.com:5432/minimax_h3?sslmode=require" {
		t.Fatal("Database.DSNOverride was not loaded from environment")
	}
}

// TestLoadReadsCredentialsFromYAML 验证MiniMax凭证和结构化数据库参数可直接从配置文件读取。
func TestLoadReadsCredentialsFromYAML(t *testing.T) {
	t.Setenv("MINIMAX_API_KEY", "")
	t.Setenv("MCP_MINIMAX_H3_POSTGRES_DSN", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte(`
minimax:
  api_key: "from-yaml-key"
database:
  driver: "postgres"
  host: "database.example.com"
  port: 5433
  user: "minimax_h3"
  password: "yaml-secret"
  name: "minimax_h3_tasks"
  ssl_mode: "require"
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.MiniMax.APIKey != "from-yaml-key" {
		t.Fatalf("Ark.APIKey = %q, want YAML value", cfg.MiniMax.APIKey)
	}
	if cfg.Database.Host != "database.example.com" ||
		cfg.Database.Port != 5433 ||
		cfg.Database.User != "minimax_h3" ||
		cfg.Database.Password != "yaml-secret" ||
		cfg.Database.Name != "minimax_h3_tasks" ||
		cfg.Database.SSLMode != "require" {
		t.Fatalf("Database structured config = %#v", cfg.Database)
	}
}

// TestLoadRejectsUnknownField 验证严格模式会拒绝未知配置字段。
func TestLoadRejectsUnknownField(t *testing.T) {
	setRequiredEnvironment(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("unknown: true\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil, want unknown field error")
	}
}

// TestConfigExampleLoads 验证仓库提供的示例配置始终可加载。
func TestConfigExampleLoads(t *testing.T) {
	t.Setenv("MINIMAX_API_KEY", "")
	t.Setenv("MCP_MINIMAX_H3_POSTGRES_DSN", "")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED", "")
	t.Setenv("TOS_ACCESS_KEY", "")
	t.Setenv("TOS_SECRET_KEY", "")
	cfg, err := Load(filepath.Join("..", "..", "config.yaml.example"))
	if err != nil {
		t.Fatalf("Load(config.yaml.example) error = %v", err)
	}
	if cfg.Server.Name != "mcp-minimax-h3" {
		t.Fatalf("Server.Name = %q, want mcp-minimax-h3", cfg.Server.Name)
	}
	if cfg.MiniMax.APIKey == "" || cfg.Database.Password == "" || cfg.Database.Name == "" {
		t.Fatal("config.yaml.example must contain redacted credential placeholders")
	}
}

// TestValidateRejectsMissingAPIKey 验证进程不会在缺少MiniMax凭证时启动。
func TestValidateRejectsMissingAPIKey(t *testing.T) {
	cfg := Default()
	cfg.Database = testDatabaseConfig()
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want missing API key error")
	}
}

// TestValidateRejectsMissingDatabasePassword 验证进程不会在数据库密码缺失时启动。
func TestValidateRejectsMissingDatabasePassword(t *testing.T) {
	cfg := Default()
	cfg.MiniMax.APIKey = "test-key"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want missing PostgreSQL password error")
	}
}

// TestValidateDoesNotExposeMalformedPostgresDSN 验证配置错误不会泄露数据库密码。
func TestValidateDoesNotExposeMalformedPostgresDSN(t *testing.T) {
	cfg := validConfig()
	cfg.Database.DSNOverride = "postgres://minimax_h3:very-secret-%zz@127.0.0.1:5432/minimax_h3"
	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() error = nil, want malformed PostgreSQL DSN error")
	}
	if strings.Contains(err.Error(), "very-secret") {
		t.Fatalf("Validate() error exposed PostgreSQL password: %v", err)
	}
}

// TestConnectionStringEscapesStructuredCredentials 验证结构化配置生成 DSN 时正确转义凭证。
func TestConnectionStringEscapesStructuredCredentials(t *testing.T) {
	cfg := testDatabaseConfig()
	cfg.Password = "secret@:/?#"
	connectionString, err := cfg.ConnectionString()
	if err != nil {
		t.Fatalf("ConnectionString() error = %v", err)
	}
	parsedURL, err := url.Parse(connectionString)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	password, ok := parsedURL.User.Password()
	if !ok || password != cfg.Password {
		t.Fatalf("parsed password = %q, want original password", password)
	}
	if parsedURL.Hostname() != cfg.Host ||
		parsedURL.Port() != "5432" ||
		strings.Trim(parsedURL.Path, "/") != cfg.Name ||
		parsedURL.Query().Get("sslmode") != cfg.SSLMode {
		t.Fatalf("generated PostgreSQL URL = %q", connectionString)
	}
}

// TestValidateRejectsInvalidStructuredDatabaseValues 验证结构化数据库字段的安全边界。
func TestValidateRejectsInvalidStructuredDatabaseValues(t *testing.T) {
	testCases := []struct {
		name   string
		mutate func(*DatabaseConfig)
	}{
		{
			name: "driver",
			mutate: func(cfg *DatabaseConfig) {
				cfg.Driver = "mysql"
			},
		},
		{
			name: "port",
			mutate: func(cfg *DatabaseConfig) {
				cfg.Port = 70000
			},
		},
		{
			name: "ssl_mode",
			mutate: func(cfg *DatabaseConfig) {
				cfg.SSLMode = "unknown"
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := testDatabaseConfig()
			testCase.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want structured database validation error")
			}
		})
	}
}

// TestValidateRejectsRelativeHTTPPath 验证 MCP HTTP 路径必须使用绝对路径。
func TestValidateRejectsRelativeHTTPPath(t *testing.T) {
	cfg := validConfig()
	cfg.HTTP.Path = "mcp"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid path error")
	}
}

// TestValidateRejectsInvalidAllowedOrigin 验证 CORS 来源不能包含路径。
func TestValidateRejectsInvalidAllowedOrigin(t *testing.T) {
	cfg := validConfig()
	cfg.HTTP.AllowedOrigins = []string{"http://127.0.0.1:8082/path"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid allowed origin error")
	}
}

// TestValidateAllowsWildcardOrigin 验证单独的星号允许任意浏览器来源。
func TestValidateAllowsWildcardOrigin(t *testing.T) {
	cfg := validConfig()
	cfg.HTTP.AllowedOrigins = []string{"*"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want wildcard origin accepted", err)
	}
}

// TestValidateRejectsMixedWildcardOrigins 验证星号不能与具体来源混用。
func TestValidateRejectsMixedWildcardOrigins(t *testing.T) {
	cfg := validConfig()
	cfg.HTTP.AllowedOrigins = []string{"*", "https://example.com"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want mixed wildcard origin error")
	}
}

// TestValidateRejectsReservedHTTPPath 验证 MCP 端点不能占用健康检查路径。
func TestValidateRejectsReservedHTTPPath(t *testing.T) {
	cfg := validConfig()
	cfg.HTTP.Path = "/healthz"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want reserved path error")
	}
}

// TestValidateRejectsInvalidArkURL 验证MiniMax基础地址必须使用安全可解析的 HTTP(S) URL。
func TestValidateRejectsInvalidArkURL(t *testing.T) {
	cfg := validConfig()
	cfg.MiniMax.BaseURL = "file:///tmp/ark"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid Ark URL error")
	}
}

// TestDefaultLASDisabled 验证旧配置升级后不会自动启用需要独立凭证的视频超分能力。
func TestDefaultLASDisabled(t *testing.T) {
	cfg := Default()
	if cfg.LAS.Enabled {
		t.Fatal("LAS.Enabled = true, want false")
	}
	if cfg.LAS.BaseURL != "https://operator.las.cn-beijing.volces.com/api/v1" {
		t.Fatalf("LAS.BaseURL = %q", cfg.LAS.BaseURL)
	}
	if cfg.LAS.TimeoutSeconds != 60 {
		t.Fatalf("LAS.TimeoutSeconds = %d, want 60", cfg.LAS.TimeoutSeconds)
	}
}

// TestDefaultTOSArchiveDisabled 验证旧配置升级后不会自动启用需要 TOS 凭证的直传和归档能力。
func TestDefaultTOSArchiveDisabled(t *testing.T) {
	cfg := Default()
	if cfg.TOSArchive.Enabled {
		t.Fatal("TOSArchive.Enabled = true, want false")
	}
	if cfg.TOSArchive.ArchiveOnSuccess != true ||
		cfg.TOSArchive.Endpoint != "tos-cn-beijing.volces.com" ||
		cfg.TOSArchive.Region != "cn-beijing" ||
		cfg.TOSArchive.Prefix != "minimax-h3/archive/" ||
		cfg.TOSArchive.UploadPrefix != "minimax-h3/uploads/" ||
		cfg.TOSArchive.ImageUploadPrefix != "minimax-h3/images/" ||
		cfg.TOSArchive.AudioUploadPrefix != "minimax-h3/audio/" ||
		cfg.TOSArchive.UploadURLExpiresSeconds != 3600 ||
		cfg.TOSArchive.TimeoutSeconds != 600 ||
		cfg.TOSArchive.MaxVideoBytes != 50<<20 ||
		cfg.TOSArchive.MaxImageBytes != 30<<20 ||
		cfg.TOSArchive.MaxAudioBytes != 15<<20 {
		t.Fatalf("TOS archive defaults = %#v", cfg.TOSArchive)
	}
}

// TestValidateEnabledTOSArchiveRejectsInvalidConfiguration 验证启用 TOS 后必须完整配置目标、凭证和传输边界。
func TestValidateEnabledTOSArchiveRejectsInvalidConfiguration(t *testing.T) {
	testCases := []struct {
		name   string
		mutate func(*TOSArchiveConfig)
	}{
		{name: "missing_access_key", mutate: func(cfg *TOSArchiveConfig) { cfg.AccessKey = "" }},
		{name: "missing_secret_key", mutate: func(cfg *TOSArchiveConfig) { cfg.SecretKey = "" }},
		{name: "invalid_endpoint", mutate: func(cfg *TOSArchiveConfig) { cfg.Endpoint = "https://tos.example.com/path" }},
		{name: "missing_region", mutate: func(cfg *TOSArchiveConfig) { cfg.Region = "" }},
		{name: "invalid_bucket", mutate: func(cfg *TOSArchiveConfig) { cfg.Bucket = "Bad_Bucket" }},
		{name: "bucket_whitespace", mutate: func(cfg *TOSArchiveConfig) { cfg.Bucket = " minimax-h3-archive " }},
		{name: "invalid_prefix", mutate: func(cfg *TOSArchiveConfig) { cfg.Prefix = "../archive/" }},
		{name: "prefix_whitespace", mutate: func(cfg *TOSArchiveConfig) { cfg.Prefix = " minimax-h3/archive/ " }},
		{name: "invalid_upload_prefix", mutate: func(cfg *TOSArchiveConfig) { cfg.UploadPrefix = "../uploads/" }},
		{name: "upload_prefix_whitespace", mutate: func(cfg *TOSArchiveConfig) { cfg.UploadPrefix = " minimax-h3/uploads/ " }},
		{name: "invalid_image_upload_prefix", mutate: func(cfg *TOSArchiveConfig) { cfg.ImageUploadPrefix = "../images/" }},
		{name: "invalid_audio_upload_prefix", mutate: func(cfg *TOSArchiveConfig) { cfg.AudioUploadPrefix = "../audio/" }},
		{name: "invalid_upload_expiry", mutate: func(cfg *TOSArchiveConfig) { cfg.UploadURLExpiresSeconds = 604801 }},
		{name: "invalid_timeout", mutate: func(cfg *TOSArchiveConfig) { cfg.TimeoutSeconds = 0 }},
		{name: "invalid_max_bytes", mutate: func(cfg *TOSArchiveConfig) { cfg.MaxVideoBytes = 0 }},
		{name: "invalid_max_image_bytes", mutate: func(cfg *TOSArchiveConfig) { cfg.MaxImageBytes = 0 }},
		{name: "invalid_max_audio_bytes", mutate: func(cfg *TOSArchiveConfig) { cfg.MaxAudioBytes = 0 }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.TOSArchive = TOSArchiveConfig{
				Enabled:                 true,
				ArchiveOnSuccess:        true,
				Endpoint:                "tos-cn-beijing.volces.com",
				Region:                  "cn-beijing",
				Bucket:                  "minimax-h3-archive",
				Prefix:                  "minimax-h3/archive/",
				UploadPrefix:            "minimax-h3/uploads/",
				ImageUploadPrefix:       "minimax-h3/images/",
				AudioUploadPrefix:       "minimax-h3/audio/",
				UploadURLExpiresSeconds: 3600,
				AccessKey:               "test-access-key",
				SecretKey:               "test-secret-key",
				TimeoutSeconds:          600,
				MaxVideoBytes:           1 << 30,
				MaxImageBytes:           30 << 20,
				MaxAudioBytes:           15 << 20,
			}
			testCase.mutate(&cfg.TOSArchive)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want TOS archive validation error")
			}
		})
	}
}

// TestLoadOverridesTOSArchiveEnvironment 验证部署环境可覆盖 TOS 直传与归档的目标、凭证和传输边界。
func TestLoadOverridesTOSArchiveEnvironment(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED", "true")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ON_SUCCESS", "false")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ENDPOINT", "tos-cn-shanghai.volces.com")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_REGION", "cn-shanghai")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_BUCKET", "archive-bucket")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_PREFIX", "videos/")
	t.Setenv("MCP_MINIMAX_H3_TOS_UPLOAD_PREFIX", "incoming/")
	t.Setenv("MCP_MINIMAX_H3_TOS_IMAGE_UPLOAD_PREFIX", "incoming-images/")
	t.Setenv("MCP_MINIMAX_H3_TOS_AUDIO_UPLOAD_PREFIX", "incoming-audio/")
	t.Setenv("MCP_MINIMAX_H3_TOS_UPLOAD_URL_EXPIRES_SECONDS", "1800")
	t.Setenv("TOS_ACCESS_KEY", "env-access-key")
	t.Setenv("TOS_SECRET_KEY", "env-secret-key")
	t.Setenv("TOS_SECURITY_TOKEN", "env-security-token")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_TIMEOUT_SECONDS", "300")
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_MAX_VIDEO_BYTES", "536870912")
	t.Setenv("MCP_MINIMAX_H3_TOS_MAX_IMAGE_BYTES", "15728640")
	t.Setenv("MCP_MINIMAX_H3_TOS_MAX_AUDIO_BYTES", "10485760")

	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.TOSArchive.Enabled ||
		cfg.TOSArchive.ArchiveOnSuccess ||
		cfg.TOSArchive.Endpoint != "tos-cn-shanghai.volces.com" ||
		cfg.TOSArchive.Region != "cn-shanghai" ||
		cfg.TOSArchive.Bucket != "archive-bucket" ||
		cfg.TOSArchive.Prefix != "videos/" ||
		cfg.TOSArchive.UploadPrefix != "incoming/" ||
		cfg.TOSArchive.ImageUploadPrefix != "incoming-images/" ||
		cfg.TOSArchive.AudioUploadPrefix != "incoming-audio/" ||
		cfg.TOSArchive.UploadURLExpiresSeconds != 1800 ||
		cfg.TOSArchive.AccessKey != "env-access-key" ||
		cfg.TOSArchive.SecretKey != "env-secret-key" ||
		cfg.TOSArchive.SecurityToken != "env-security-token" ||
		cfg.TOSArchive.TimeoutSeconds != 300 ||
		cfg.TOSArchive.MaxVideoBytes != 536870912 ||
		cfg.TOSArchive.MaxImageBytes != 15728640 ||
		cfg.TOSArchive.MaxAudioBytes != 10485760 {
		t.Fatalf("TOS archive environment overrides = %#v", cfg.TOSArchive)
	}
}

// TestLoadRejectsInvalidTOSArchiveEnvironment 验证归档布尔值和数值环境变量必须严格可解析。
func TestLoadRejectsInvalidTOSArchiveEnvironment(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED", "sometimes")
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("Load() error = nil, want invalid TOS archive environment error")
	}
}

// TestValidateDisabledLASDoesNotRequireCredentials 验证 LAS 关闭时不会破坏现有部署启动。
func TestValidateDisabledLASDoesNotRequireCredentials(t *testing.T) {
	cfg := validConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

// TestValidateEnabledLASRejectsInvalidConfiguration 验证启用 LAS 后必须完整配置凭证、端点和 TOS 目录。
func TestValidateEnabledLASRejectsInvalidConfiguration(t *testing.T) {
	testCases := []struct {
		name   string
		mutate func(*LASConfig)
	}{
		{
			name: "missing_api_key",
			mutate: func(cfg *LASConfig) {
				cfg.APIKey = ""
			},
		},
		{
			name: "invalid_base_url",
			mutate: func(cfg *LASConfig) {
				cfg.BaseURL = "file:///tmp/las"
			},
		},
		{
			name: "invalid_output_tos_path",
			mutate: func(cfg *LASConfig) {
				cfg.OutputTOSPath = "https://example.com/output/"
			},
		},
		{
			name: "invalid_timeout",
			mutate: func(cfg *LASConfig) {
				cfg.TimeoutSeconds = 0
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.LAS = LASConfig{
				Enabled:        true,
				APIKey:         "las-test-key",
				BaseURL:        "https://operator.las.cn-beijing.volces.com/api/v1",
				OutputTOSPath:  "tos://bucket/upscale/",
				TimeoutSeconds: 60,
			}
			testCase.mutate(&cfg.LAS)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want LAS validation error")
			}
		})
	}
}

// TestLoadOverridesLASEnvironment 验证部署环境可覆盖 LAS 总开关、凭证、端点、目录和超时。
func TestLoadOverridesLASEnvironment(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("MCP_MINIMAX_H3_LAS_ENABLED", "true")
	t.Setenv("LAS_API_KEY", "las-env-key")
	t.Setenv("MCP_MINIMAX_H3_LAS_BASE_URL", "https://las.example.com/api/v1")
	t.Setenv("MCP_MINIMAX_H3_LAS_OUTPUT_TOS_PATH", "tos://bucket/env-output/")
	t.Setenv("MCP_MINIMAX_H3_LAS_TIMEOUT_SECONDS", "45")

	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.LAS.Enabled ||
		cfg.LAS.APIKey != "las-env-key" ||
		cfg.LAS.BaseURL != "https://las.example.com/api/v1" ||
		cfg.LAS.OutputTOSPath != "tos://bucket/env-output/" ||
		cfg.LAS.TimeoutSeconds != 45 {
		t.Fatalf("LAS environment overrides = %#v", cfg.LAS)
	}
}

// TestLoadRejectsInvalidLASEnvironment 验证 LAS 布尔值和超时环境变量必须严格可解析。
func TestLoadRejectsInvalidLASEnvironment(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("MCP_MINIMAX_H3_LAS_ENABLED", "sometimes")
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("Load() error = nil, want invalid LAS environment error")
	}
}

// TestValidateRejectsInvalidPollingBounds 验证默认等待时间不能超过服务端上限。
func TestValidateRejectsInvalidPollingBounds(t *testing.T) {
	cfg := validConfig()
	cfg.Polling.DefaultWaitSeconds = cfg.Polling.MaxWaitSeconds + 1
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid polling bounds error")
	}
}

// validConfig 返回包含测试凭证的有效配置。
func validConfig() Config {
	cfg := Default()
	cfg.MiniMax.APIKey = "test-key"
	cfg.Database = testDatabaseConfig()
	return cfg
}

// setRequiredEnvironment 注入配置加载测试所需的MiniMax和 PostgreSQL 凭证。
func setRequiredEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("MINIMAX_API_KEY", "test-key")
	t.Setenv("MCP_MINIMAX_H3_POSTGRES_DSN", testPostgresDSN())
	t.Setenv("MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED", "")
	t.Setenv("TOS_ACCESS_KEY", "")
	t.Setenv("TOS_SECRET_KEY", "")
	t.Setenv("TOS_SECURITY_TOKEN", "")
}

// testPostgresDSN 返回不会被测试实际连接的合法 PostgreSQL URL。
func testPostgresDSN() string {
	return "postgres://minimax_h3:test@127.0.0.1:5432/minimax_h3_test?sslmode=disable"
}

// testDatabaseConfig 返回不会被测试实际连接的结构化 PostgreSQL 配置。
func testDatabaseConfig() DatabaseConfig {
	cfg := Default().Database
	cfg.User = "minimax_h3"
	cfg.Password = "test"
	cfg.Name = "minimax_h3_test"
	return cfg
}

// allToolsEnabled 判断全部 MiniMax-H3 与 LAS 工具开关是否默认启用。
func allToolsEnabled(tools ToolConfig) bool {
	return tools.ValidateVideoTask.Enabled &&
		tools.CreateVideoTask.Enabled &&
		tools.GetVideoTask.Enabled &&
		tools.WaitVideoTask.Enabled &&
		tools.ListVideoTasks.Enabled &&
		tools.DeleteVideoTask.Enabled &&
		tools.ValidateVideoUpscaleTask.Enabled &&
		tools.CreateVideoUpscaleTask.Enabled &&
		tools.WaitVideoUpscaleTask.Enabled &&
		tools.ArchiveVideoTask.Enabled &&
		tools.CreateVideoUploadURL.Enabled &&
		tools.CreateImageUploadURL.Enabled &&
		tools.CreateAudioUploadURL.Enabled
}
