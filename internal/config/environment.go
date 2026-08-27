package config

import (
	"os"
	"strconv"
	"strings"
)

// applyEnvironment 应用部署时注入的敏感值和常用覆盖项；空环境变量不会覆盖文件值。
func applyEnvironment(cfg *Config) error {
	overrideString(&cfg.Server.Name, "MCP_MINIMAX_H3_SERVER_NAME")
	overrideString(&cfg.Server.Version, "MCP_MINIMAX_H3_SERVER_VERSION")
	overrideString(&cfg.Server.Instructions, "MCP_MINIMAX_H3_SERVER_INSTRUCTIONS")
	overrideString(&cfg.HTTP.Addr, "MCP_MINIMAX_H3_HTTP_ADDR")
	overrideString(&cfg.HTTP.Path, "MCP_MINIMAX_H3_HTTP_PATH")
	overrideString(&cfg.HTTP.BearerToken, "MCP_MINIMAX_H3_HTTP_BEARER_TOKEN")
	overrideStrings(&cfg.HTTP.AllowedOrigins, "MCP_MINIMAX_H3_HTTP_ALLOWED_ORIGINS")
	overrideString(&cfg.Logging.Level, "MCP_MINIMAX_H3_LOG_LEVEL")
	overrideString(&cfg.Logging.Format, "MCP_MINIMAX_H3_LOG_FORMAT")
	overrideString(&cfg.MiniMax.BaseURL, "MCP_MINIMAX_H3_API_BASE_URL")
	overrideString(&cfg.MiniMax.APIKey, "MINIMAX_API_KEY")
	if err := overrideBool(&cfg.LAS.Enabled, "MCP_MINIMAX_H3_LAS_ENABLED"); err != nil {
		return err
	}
	overrideString(&cfg.LAS.APIKey, "LAS_API_KEY")
	overrideString(&cfg.LAS.BaseURL, "MCP_MINIMAX_H3_LAS_BASE_URL")
	overrideString(&cfg.LAS.OutputTOSPath, "MCP_MINIMAX_H3_LAS_OUTPUT_TOS_PATH")
	if err := overrideInt(&cfg.LAS.TimeoutSeconds, "MCP_MINIMAX_H3_LAS_TIMEOUT_SECONDS"); err != nil {
		return err
	}
	if err := overrideBool(&cfg.TOSArchive.Enabled, "MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED"); err != nil {
		return err
	}
	if err := overrideBool(&cfg.TOSArchive.ArchiveOnSuccess, "MCP_MINIMAX_H3_TOS_ARCHIVE_ON_SUCCESS"); err != nil {
		return err
	}
	overrideString(&cfg.TOSArchive.Endpoint, "MCP_MINIMAX_H3_TOS_ARCHIVE_ENDPOINT")
	overrideString(&cfg.TOSArchive.Region, "MCP_MINIMAX_H3_TOS_ARCHIVE_REGION")
	overrideString(&cfg.TOSArchive.Bucket, "MCP_MINIMAX_H3_TOS_ARCHIVE_BUCKET")
	overrideString(&cfg.TOSArchive.Prefix, "MCP_MINIMAX_H3_TOS_ARCHIVE_PREFIX")
	overrideString(&cfg.TOSArchive.UploadPrefix, "MCP_MINIMAX_H3_TOS_UPLOAD_PREFIX")
	overrideString(&cfg.TOSArchive.ImageUploadPrefix, "MCP_MINIMAX_H3_TOS_IMAGE_UPLOAD_PREFIX")
	overrideString(&cfg.TOSArchive.AudioUploadPrefix, "MCP_MINIMAX_H3_TOS_AUDIO_UPLOAD_PREFIX")
	if err := overrideInt(&cfg.TOSArchive.UploadURLExpiresSeconds, "MCP_MINIMAX_H3_TOS_UPLOAD_URL_EXPIRES_SECONDS"); err != nil {
		return err
	}
	overrideString(&cfg.TOSArchive.AccessKey, "TOS_ACCESS_KEY")
	overrideString(&cfg.TOSArchive.SecretKey, "TOS_SECRET_KEY")
	overrideString(&cfg.TOSArchive.SecurityToken, "TOS_SECURITY_TOKEN")
	if err := overrideInt(&cfg.TOSArchive.TimeoutSeconds, "MCP_MINIMAX_H3_TOS_ARCHIVE_TIMEOUT_SECONDS"); err != nil {
		return err
	}
	if err := overrideInt64(&cfg.TOSArchive.MaxVideoBytes, "MCP_MINIMAX_H3_TOS_ARCHIVE_MAX_VIDEO_BYTES"); err != nil {
		return err
	}
	if err := overrideInt64(&cfg.TOSArchive.MaxImageBytes, "MCP_MINIMAX_H3_TOS_MAX_IMAGE_BYTES"); err != nil {
		return err
	}
	if err := overrideInt64(&cfg.TOSArchive.MaxAudioBytes, "MCP_MINIMAX_H3_TOS_MAX_AUDIO_BYTES"); err != nil {
		return err
	}
	overrideString(&cfg.Database.DSNOverride, "MCP_MINIMAX_H3_POSTGRES_DSN")
	return nil
}

// overrideString 只在环境变量非空时覆盖配置，避免部署系统注入空值破坏默认行为。
func overrideString(target *string, key string) {
	if value := os.Getenv(key); value != "" {
		*target = value
	}
}

// overrideStrings 将逗号分隔的非空环境变量解析为字符串列表。
func overrideStrings(target *[]string, key string) {
	value := os.Getenv(key)
	if value == "" {
		return
	}
	items := strings.Split(value, ",")
	values := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	*target = values
}

// overrideBool 将非空环境变量严格解析为布尔值，非法值直接阻止服务启动。
func overrideBool(target *bool, key string) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return err
	}
	*target = parsed
	return nil
}

// overrideInt 将非空环境变量严格解析为十进制整数，非法值直接阻止服务启动。
func overrideInt(target *int, key string) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return err
	}
	*target = parsed
	return nil
}

// overrideInt64 将非空环境变量严格解析为十进制 int64，供字节数等大值配置使用。
func overrideInt64(target *int64, key string) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return err
	}
	*target = parsed
	return nil
}
