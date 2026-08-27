package config

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var tosBucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// Validate 校验会影响协议身份、网络暴露、MiniMax 调用和轮询边界的配置。
func (c Config) Validate() error {
	if strings.TrimSpace(c.Server.Name) == "" {
		return errors.New("server.name 不能为空")
	}
	if strings.TrimSpace(c.Server.Version) == "" {
		return errors.New("server.version 不能为空")
	}
	if c.Logging.Level != "debug" && c.Logging.Level != "info" && c.Logging.Level != "warn" && c.Logging.Level != "error" {
		return errors.New("logging.level 仅支持 debug、info、warn 或 error")
	}
	if c.Logging.Format != "text" && c.Logging.Format != "json" {
		return errors.New("logging.format 仅支持 text 或 json")
	}
	if err := c.HTTP.Validate(); err != nil {
		return err
	}
	if err := c.MiniMax.Validate(); err != nil {
		return err
	}
	if err := c.LAS.Validate(); err != nil {
		return err
	}
	if err := c.TOSArchive.Validate(); err != nil {
		return err
	}
	if err := c.Database.Validate(); err != nil {
		return err
	}
	if err := c.Polling.Validate(); err != nil {
		return err
	}
	return nil
}

// Validate 校验 Streamable HTTP 的监听、路由和跨域边界。
func (c HTTPConfig) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("http.addr 不能为空")
	}
	if !strings.HasPrefix(c.Path, "/") {
		return errors.New("http.path 必须以 / 开头")
	}
	if c.Path == "/healthz" || strings.ContainsAny(c.Path, ":*") {
		return errors.New("http.path 不能占用 /healthz 或包含 Gin 路由参数")
	}
	if len(c.AllowedOrigins) == 0 {
		return errors.New("http.allowed_origins 至少需要一个来源")
	}
	for _, origin := range c.AllowedOrigins {
		if origin == "*" {
			if len(c.AllowedOrigins) != 1 {
				return errors.New("http.allowed_origins 使用 * 时不能同时配置其他来源")
			}
			continue
		}
		parsedOrigin, err := url.Parse(origin)
		if err != nil {
			return err
		}
		if (parsedOrigin.Scheme != "http" && parsedOrigin.Scheme != "https") ||
			parsedOrigin.Host == "" ||
			parsedOrigin.User != nil ||
			parsedOrigin.Path != "" ||
			parsedOrigin.RawQuery != "" ||
			parsedOrigin.Fragment != "" {
			return errors.New("http.allowed_origins 必须是 * 或仅包含 scheme 和 host 的 HTTP(S) 来源")
		}
	}
	if c.ReadHeaderTimeoutSeconds <= 0 {
		return errors.New("http.read_header_timeout_seconds 必须大于 0")
	}
	if c.ShutdownTimeoutSeconds <= 0 {
		return errors.New("http.shutdown_timeout_seconds 必须大于 0")
	}
	return nil
}

// Validate 校验 MiniMax 凭证、官方端点和调用超时。
func (c MiniMaxConfig) Validate() error {
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("minimax.api_key 或 MINIMAX_API_KEY 不能为空")
	}
	parsedURL, err := url.Parse(strings.TrimRight(strings.TrimSpace(c.BaseURL), "/"))
	if err != nil {
		return err
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
		parsedURL.Host == "" ||
		parsedURL.User != nil ||
		parsedURL.RawQuery != "" ||
		parsedURL.Fragment != "" {
		return errors.New("minimax.base_url 必须是合法且不含认证信息、查询参数或片段的 HTTP(S) 基础地址")
	}
	if c.TimeoutSeconds <= 0 {
		return errors.New("minimax.timeout_seconds 必须大于 0")
	}
	return nil
}

// Validate 校验启用后的 LAS 凭证、Operator 端点、TOS 输出目录和单次请求超时。
func (c LASConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("las.api_key 或 LAS_API_KEY 不能为空")
	}
	parsedURL, err := url.Parse(strings.TrimRight(strings.TrimSpace(c.BaseURL), "/"))
	if err != nil {
		return err
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
		parsedURL.Host == "" ||
		parsedURL.User != nil ||
		parsedURL.RawQuery != "" ||
		parsedURL.Fragment != "" {
		return errors.New("las.base_url 必须是合法且不含认证信息、查询参数或片段的 HTTP(S) 基础地址")
	}
	outputURL, err := url.Parse(strings.TrimSpace(c.OutputTOSPath))
	if err != nil {
		return err
	}
	if outputURL.Scheme != "tos" ||
		outputURL.Host == "" ||
		strings.Trim(outputURL.Path, "/") == "" ||
		!strings.HasSuffix(outputURL.Path, "/") ||
		outputURL.User != nil ||
		outputURL.RawQuery != "" ||
		outputURL.Fragment != "" {
		return errors.New("las.output_tos_path 必须是包含 Bucket 和目录且以 / 结尾的 tos:// 路径")
	}
	if c.TimeoutSeconds <= 0 || c.TimeoutSeconds > 600 {
		return errors.New("las.timeout_seconds 必须在 1 到 600 之间")
	}
	return nil
}

// Validate 校验启用后的 TOS 直传、归档目标、凭证和传输边界。
func (c TOSArchiveConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.AccessKey) == "" {
		return errors.New("tos_archive.access_key 或 TOS_ACCESS_KEY 不能为空")
	}
	if strings.TrimSpace(c.SecretKey) == "" {
		return errors.New("tos_archive.secret_key 或 TOS_SECRET_KEY 不能为空")
	}
	endpoint := strings.TrimSpace(c.Endpoint)
	if strings.Contains(endpoint, "://") ||
		strings.ContainsAny(endpoint, "/?#@") ||
		strings.Contains(endpoint, ":") ||
		endpoint == "" {
		return errors.New("tos_archive.endpoint 必须是不含协议、端口、路径或认证信息的 TOS 域名")
	}
	if strings.TrimSpace(c.Region) == "" {
		return errors.New("tos_archive.region 不能为空")
	}
	bucket := strings.TrimSpace(c.Bucket)
	if bucket != c.Bucket {
		return errors.New("tos_archive.bucket 不能包含首尾空白")
	}
	if !tosBucketPattern.MatchString(bucket) {
		return errors.New("tos_archive.bucket 必须是 3 到 63 位小写字母、数字或连字符")
	}
	if err := validateTOSPrefix(c.Prefix, "tos_archive.prefix"); err != nil {
		return err
	}
	if err := validateTOSPrefix(c.UploadPrefix, "tos_archive.upload_prefix"); err != nil {
		return err
	}
	if err := validateTOSPrefix(c.ImageUploadPrefix, "tos_archive.image_upload_prefix"); err != nil {
		return err
	}
	if err := validateTOSPrefix(c.AudioUploadPrefix, "tos_archive.audio_upload_prefix"); err != nil {
		return err
	}
	if c.UploadURLExpiresSeconds < 1 || c.UploadURLExpiresSeconds > 604800 {
		return errors.New("tos_archive.upload_url_expires_seconds 必须在 1 到 604800 之间")
	}
	if c.TimeoutSeconds < 1 || c.TimeoutSeconds > 3600 {
		return errors.New("tos_archive.timeout_seconds 必须在 1 到 3600 之间")
	}
	if c.MaxVideoBytes < 1 || c.MaxVideoBytes > 10<<30 {
		return errors.New("tos_archive.max_video_bytes 必须在 1 字节到 10 GiB 之间")
	}
	if c.MaxImageBytes < 1 || c.MaxImageBytes > 1<<30 {
		return errors.New("tos_archive.max_image_bytes 必须在 1 字节到 1 GiB 之间")
	}
	if c.MaxAudioBytes < 1 || c.MaxAudioBytes > 1<<30 {
		return errors.New("tos_archive.max_audio_bytes 必须在 1 字节到 1 GiB 之间")
	}
	return nil
}

// validateTOSPrefix 校验服务端固定 TOS 对象键前缀不能逃逸到其他目录。
func validateTOSPrefix(prefix string, field string) error {
	trimmed := strings.TrimSpace(prefix)
	if trimmed != prefix {
		return errors.New(field + " 不能包含首尾空白")
	}
	prefix = trimmed
	if prefix == "" ||
		strings.HasPrefix(prefix, "/") ||
		!strings.HasSuffix(prefix, "/") ||
		strings.Contains(prefix, "\\") {
		return errors.New(field + " 必须是非空、相对且以 / 结尾的对象键前缀")
	}
	for _, segment := range strings.Split(prefix, "/") {
		if segment == "." || segment == ".." {
			return errors.New(field + " 不能包含 . 或 .. 路径段")
		}
	}
	return nil
}

// Validate 校验 PostgreSQL 连接配置和 XORM 连接池边界。
func (c DatabaseConfig) Validate() error {
	if err := c.validateConnection(); err != nil {
		return err
	}
	if c.MaxOpenConns <= 0 {
		return errors.New("database.max_open_conns 必须大于 0")
	}
	if c.MaxIdleConns < 0 || c.MaxIdleConns > c.MaxOpenConns {
		return errors.New("database.max_idle_conns 必须在 0 到 database.max_open_conns 之间")
	}
	if c.ConnMaxLifetimeSeconds <= 0 {
		return errors.New("database.conn_max_lifetime_seconds 必须大于 0")
	}
	if c.ConnectTimeoutSeconds <= 0 || c.ConnectTimeoutSeconds > 300 {
		return errors.New("database.connect_timeout_seconds 必须在 1 到 300 之间")
	}
	return nil
}

// Validate 校验等待工具的默认值和最长占用时间。
func (c PollingConfig) Validate() error {
	if c.IntervalSeconds <= 0 {
		return errors.New("polling.interval_seconds 必须大于 0")
	}
	if c.DefaultWaitSeconds <= 0 {
		return errors.New("polling.default_wait_seconds 必须大于 0")
	}
	if c.MaxWaitSeconds <= 0 || c.MaxWaitSeconds > 300 {
		return errors.New("polling.max_wait_seconds 必须在 1 到 300 之间")
	}
	if c.DefaultWaitSeconds > c.MaxWaitSeconds {
		return errors.New("polling.default_wait_seconds 不能大于 polling.max_wait_seconds")
	}
	if c.IntervalSeconds > c.MaxWaitSeconds {
		return errors.New("polling.interval_seconds 不能大于 polling.max_wait_seconds")
	}
	return nil
}
