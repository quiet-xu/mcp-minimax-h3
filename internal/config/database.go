package config

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

const (
	// DatabaseDriverPostgres 表示任务记录使用 PostgreSQL。
	DatabaseDriverPostgres = "postgres"
)

// supportedPostgresSSLModes 限制 PGX 可接受的 TLS 策略，防止任意查询参数进入生成的连接串。
var supportedPostgresSSLModes = map[string]struct{}{
	"disable":     {},
	"allow":       {},
	"prefer":      {},
	"require":     {},
	"verify-ca":   {},
	"verify-full": {},
}

// ConnectionString 根据结构化数据库配置生成供 PGX/XORM 使用的 PostgreSQL URL。
func (c DatabaseConfig) ConnectionString() (string, error) {
	if err := c.validateConnection(); err != nil {
		return "", err
	}
	if strings.TrimSpace(c.DSNOverride) != "" {
		return c.DSNOverride, nil
	}

	query := url.Values{}
	query.Set("sslmode", c.SSLMode)
	connectionURL := url.URL{
		Scheme:   DatabaseDriverPostgres,
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(strings.TrimSpace(c.Host), strconv.Itoa(c.Port)),
		Path:     strings.TrimSpace(c.Name),
		RawQuery: query.Encode(),
	}
	return connectionURL.String(), nil
}

// validateConnection 校验环境变量 DSN 覆盖或结构化 PostgreSQL 连接参数。
func (c DatabaseConfig) validateConnection() error {
	if strings.TrimSpace(c.DSNOverride) != "" {
		return validatePostgresDSN(c.DSNOverride)
	}
	if strings.TrimSpace(c.Driver) != DatabaseDriverPostgres {
		return errors.New("database.driver 仅支持 postgres")
	}
	if strings.TrimSpace(c.Host) == "" {
		return errors.New("database.host 不能为空")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return errors.New("database.port 必须在 1 到 65535 之间")
	}
	if strings.TrimSpace(c.User) == "" {
		return errors.New("database.user 不能为空")
	}
	if strings.TrimSpace(c.Password) == "" {
		return errors.New("database.password 不能为空")
	}
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("database.name 不能为空")
	}
	if _, ok := supportedPostgresSSLModes[c.SSLMode]; !ok {
		return errors.New("database.ssl_mode 仅支持 disable、allow、prefer、require、verify-ca 或 verify-full")
	}
	return nil
}

// validatePostgresDSN 校验环境变量覆盖值且不在错误中回显可能包含密码的原文。
func validatePostgresDSN(dsn string) error {
	parsedURL, err := url.Parse(dsn)
	if err != nil {
		return errors.New("MCP_MINIMAX_H3_POSTGRES_DSN 不是合法的 PostgreSQL URL")
	}
	if (parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") ||
		parsedURL.Host == "" ||
		strings.Trim(parsedURL.Path, "/") == "" ||
		parsedURL.Fragment != "" {
		return errors.New("MCP_MINIMAX_H3_POSTGRES_DSN 必须是包含主机和数据库名的 postgres:// 或 postgresql:// URL")
	}
	return nil
}
