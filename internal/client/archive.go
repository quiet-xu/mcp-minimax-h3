package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"

	"mcp-minimax-h3/internal/config"
)

var (
	// ErrArchiveVideoTooLarge 表示源视频超过服务端允许的归档字节数。
	ErrArchiveVideoTooLarge = errors.New("归档视频超过配置的最大字节数")
	// ErrArchiveObjectAlreadyExists 表示并发请求已创建相同的确定性 TOS 对象。
	ErrArchiveObjectAlreadyExists = errors.New("归档对象已存在")
	// archiveTaskIDPattern 限制任务 ID 只能成为单层安全对象名。
	archiveTaskIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
)

// VideoArchiveClient 定义把 MiniMax 临时视频流式归档到固定 TOS 位置的能力。
type VideoArchiveClient interface {
	// Archive 幂等归档一个 MiniMax 任务视频并返回永久 TOS 地址。
	Archive(context.Context, string, string) (string, error)
}

// archiveObjectStore 隔离官方 TOS SDK 的对象存在检查和流式上传方法。
type archiveObjectStore interface {
	// Exists 判断固定 Bucket 中的对象是否已经存在。
	Exists(context.Context, string, string) (bool, error)
	// Put 把 Reader 流式写入固定 Bucket 和对象键。
	Put(context.Context, string, string, io.Reader, int64) error
}

// videoArchiveClient 编排受限 HTTPS 下载和幂等 TOS 对象写入。
type videoArchiveClient struct {
	// cfg 保存固定归档目标和大小边界。
	cfg config.TOSArchiveConfig
	// httpClient 对源视频下载施加超时和重定向限制。
	httpClient *http.Client
	// objectStore 负责与 TOS 交互。
	objectStore archiveObjectStore
}

// tosArchiveObjectStore 使用火山引擎官方 TOS Go SDK 访问对象存储。
type tosArchiveObjectStore struct {
	// client 是已配置静态或临时凭证的官方 TOS ClientV2。
	client *tos.ClientV2
}

// NewVideoArchiveClient 使用官方 TOS SDK 创建视频归档客户端。
func NewVideoArchiveClient(cfg config.TOSArchiveConfig) VideoArchiveClient {
	transportConfig := &tos.TransportConfig{
		DialTimeout:           10 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ReadTimeout:           time.Duration(cfg.TimeoutSeconds) * time.Second,
		WriteTimeout:          time.Duration(cfg.TimeoutSeconds) * time.Second,
		IdleConnTimeout:       90 * time.Second,
		FollowRedirectTimes:   0,
	}
	sdkClient, err := tos.NewClientV2(
		strings.TrimSpace(cfg.Endpoint),
		tos.WithRegion(strings.TrimSpace(cfg.Region)),
		tos.WithCredentialsProvider(tos.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			cfg.SecurityToken,
		)),
		tos.WithTransportConfig(transportConfig),
		tos.WithEnableCRC(true),
		tos.WithMaxRetryCount(0),
	)
	if err != nil {
		panic("client: 初始化 TOS 归档客户端失败: " + err.Error())
	}
	return newVideoArchiveClient(cfg, archiveHTTPClient(cfg.TimeoutSeconds), &tosArchiveObjectStore{
		client: sdkClient,
	})
}

// newVideoArchiveClient 使用可注入依赖创建归档客户端，供同包测试隔离外部网络。
func newVideoArchiveClient(
	cfg config.TOSArchiveConfig,
	httpClient *http.Client,
	objectStore archiveObjectStore,
) VideoArchiveClient {
	if httpClient == nil {
		httpClient = archiveHTTPClient(cfg.TimeoutSeconds)
	} else {
		clientCopy := *httpClient
		clientCopy.Timeout = time.Duration(cfg.TimeoutSeconds) * time.Second
		clientCopy.CheckRedirect = archiveRedirectPolicy
		httpClient = &clientCopy
	}
	return &videoArchiveClient{cfg: cfg, httpClient: httpClient, objectStore: objectStore}
}

// archiveHTTPClient 创建禁止协议降级且限制重定向次数的源视频下载客户端。
func archiveHTTPClient(timeoutSeconds int) *http.Client {
	return &http.Client{
		Timeout:       time.Duration(timeoutSeconds) * time.Second,
		CheckRedirect: archiveRedirectPolicy,
	}
}

// archiveRedirectPolicy 只允许最多三次 HTTPS 重定向，避免签名地址被带到不安全协议。
func archiveRedirectPolicy(request *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return errors.New("归档视频重定向次数超过 3 次")
	}
	if request.URL.Scheme != "https" || request.URL.User != nil {
		return errors.New("归档视频重定向必须继续使用无认证信息的 HTTPS 地址")
	}
	return nil
}

// Archive 幂等地复用或创建 `<prefix><task-id>.mp4` TOS 对象。
func (c *videoArchiveClient) Archive(
	ctx context.Context,
	taskID string,
	sourceURL string,
) (string, error) {
	archiveContext, cancel := context.WithTimeout(
		ctx,
		time.Duration(c.cfg.TimeoutSeconds)*time.Second,
	)
	defer cancel()

	taskID = strings.TrimSpace(taskID)
	if !archiveTaskIDPattern.MatchString(taskID) {
		return "", errors.New("归档任务 id 只能包含字母、数字、点、下划线或连字符")
	}
	parsedSource, err := url.Parse(strings.TrimSpace(sourceURL))
	if err != nil {
		return "", errors.New("归档源不是合法的 HTTPS 地址")
	}
	if parsedSource.Scheme != "https" || parsedSource.Host == "" || parsedSource.User != nil {
		return "", errors.New("归档源必须是无认证信息的 HTTPS 地址")
	}

	key := c.cfg.Prefix + taskID + ".mp4"
	tosURL := "tos://" + c.cfg.Bucket + "/" + key
	exists, err := c.objectStore.Exists(archiveContext, c.cfg.Bucket, key)
	if err != nil {
		return "", err
	}
	if exists {
		return tosURL, nil
	}

	request, err := http.NewRequestWithContext(archiveContext, http.MethodGet, parsedSource.String(), nil)
	if err != nil {
		return "", errors.New("无法创建归档视频下载请求")
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			return "", fmt.Errorf("归档视频下载失败: %w", requestErr.Err)
		}
		return "", errors.New("归档视频下载失败")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("归档视频下载返回 HTTP %d", response.StatusCode)
	}
	if response.ContentLength > c.cfg.MaxVideoBytes {
		return "", ErrArchiveVideoTooLarge
	}

	contentLength := response.ContentLength
	if contentLength < 0 {
		contentLength = -1
	}
	reader := &archiveSizeReader{source: response.Body, remaining: c.cfg.MaxVideoBytes}
	err = c.objectStore.Put(archiveContext, c.cfg.Bucket, key, reader, contentLength)
	if err == nil {
		return tosURL, nil
	}
	if !errors.Is(err, ErrArchiveObjectAlreadyExists) {
		return "", err
	}
	exists, headErr := c.objectStore.Exists(archiveContext, c.cfg.Bucket, key)
	if headErr != nil {
		return "", headErr
	}
	if !exists {
		return "", err
	}
	return tosURL, nil
}

// Exists 使用 HeadObjectV2 判断对象是否存在，404 被转换为正常的不存在结果。
func (s *tosArchiveObjectStore) Exists(
	ctx context.Context,
	bucket string,
	key string,
) (bool, error) {
	_, err := s.client.HeadObjectV2(ctx, &tos.HeadObjectV2Input{Bucket: bucket, Key: key})
	if err == nil {
		return true, nil
	}
	if tos.StatusCode(err) == http.StatusNotFound {
		return false, nil
	}
	return false, err
}

// Put 使用禁止覆盖的单对象上传把视频 Reader 直接写入 TOS。
func (s *tosArchiveObjectStore) Put(
	ctx context.Context,
	bucket string,
	key string,
	content io.Reader,
	contentLength int64,
) error {
	_, err := s.client.PutObjectV2(ctx, &tos.PutObjectV2Input{
		PutObjectBasicInput: tos.PutObjectBasicInput{
			Bucket:          bucket,
			Key:             key,
			ContentLength:   contentLength,
			ContentType:     "video/mp4",
			ForbidOverwrite: true,
		},
		Content: content,
	})
	if err != nil && (tos.StatusCode(err) == http.StatusConflict || tos.StatusCode(err) == http.StatusPreconditionFailed) {
		return ErrArchiveObjectAlreadyExists
	}
	return err
}

// archiveSizeReader 在未知长度或响应长度不可信时阻止读取超过配置上限的字节。
type archiveSizeReader struct {
	// source 是源视频响应体。
	source io.Reader
	// remaining 是仍允许向 TOS 提供的字节数。
	remaining int64
}

// Read 在达到上限后探测一个额外字节，确认超限时返回稳定错误并中止上传。
func (r *archiveSizeReader) Read(buffer []byte) (int, error) {
	if r.remaining <= 0 {
		var probe [1]byte
		count, err := r.source.Read(probe[:])
		if count > 0 {
			return 0, ErrArchiveVideoTooLarge
		}
		return 0, err
	}
	if int64(len(buffer)) > r.remaining {
		buffer = buffer[:r.remaining]
	}
	count, err := r.source.Read(buffer)
	r.remaining -= int64(count)
	return count, err
}
