package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// UploadURLSigner 定义为固定 TOS 媒体对象生成受限 PUT 预签名地址的能力。
type UploadURLSigner interface {
	// Sign 使用官方 TOS SDK 绑定对象键、大小、类型和禁止覆盖头。
	Sign(context.Context, models.UploadSignInput) (models.UploadSignature, error)
}

// VideoUploadURLSigner 是 UploadURLSigner 的兼容别名。
type VideoUploadURLSigner = UploadURLSigner

// tosVideoUploadURLSigner 使用火山引擎官方 TOS Go SDK 生成上传地址。
type tosVideoUploadURLSigner struct {
	// bucket 是调用方不能覆盖的服务端固定 Bucket。
	bucket string
	// client 是配置了静态或临时凭证的官方 TOS ClientV2。
	client *tos.ClientV2
}

// NewUploadURLSigner 使用现有 TOS 凭证创建媒体上传 URL 签名器。
func NewUploadURLSigner(cfg config.TOSArchiveConfig) UploadURLSigner {
	sdkClient, err := tos.NewClientV2(
		strings.TrimSpace(cfg.Endpoint),
		tos.WithRegion(strings.TrimSpace(cfg.Region)),
		tos.WithCredentialsProvider(tos.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			cfg.SecurityToken,
		)),
	)
	if err != nil {
		panic("client: 初始化 TOS 上传 URL 签名器失败: " + err.Error())
	}
	return &tosVideoUploadURLSigner{bucket: strings.TrimSpace(cfg.Bucket), client: sdkClient}
}

// NewVideoUploadURLSigner 创建媒体上传 URL 签名器，保留原方法名兼容现有装配代码。
func NewVideoUploadURLSigner(cfg config.TOSArchiveConfig) VideoUploadURLSigner {
	return NewUploadURLSigner(cfg)
}

// Sign 生成只允许 PUT 单个对象且绑定内容长度、类型和禁止覆盖头的预签名地址。
func (s *tosVideoUploadURLSigner) Sign(
	ctx context.Context,
	input models.UploadSignInput,
) (models.UploadSignature, error) {
	if err := ctx.Err(); err != nil {
		return models.UploadSignature{}, err
	}
	output, err := s.client.PreSignedURL(&tos.PreSignedURLInput{
		HTTPMethod: http.MethodPut,
		Bucket:     s.bucket,
		Key:        input.ObjectKey,
		Expires:    int64(input.ExpiresSeconds),
		Header: map[string]string{
			"Content-Length":         strconv.FormatInt(input.ContentLength, 10),
			"Content-Type":           input.ContentType,
			"X-Tos-Forbid-Overwrite": "true",
		},
		IsSignedAllHeaders: true,
	})
	if err != nil {
		return models.UploadSignature{}, err
	}
	expiresAt, err := videoUploadExpiresAt(output.SignedUrl)
	if err != nil {
		return models.UploadSignature{}, err
	}
	return models.UploadSignature{
		UploadURL: output.SignedUrl,
		Headers:   output.SignedHeader,
		ExpiresAt: expiresAt,
	}, nil
}

// videoUploadExpiresAt 从官方 SDK 生成的签名参数中计算与 TOS 一致的准确失效时间。
func videoUploadExpiresAt(signedURL string) (time.Time, error) {
	parsed, err := url.Parse(signedURL)
	if err != nil {
		return time.Time{}, errors.New("无法解析 TOS 预签名地址失效时间")
	}
	signedAt, err := time.Parse("20060102T150405Z", parsed.Query().Get("X-Tos-Date"))
	if err != nil {
		return time.Time{}, errors.New("TOS 预签名地址缺少合法签名时间")
	}
	expiresSeconds, err := strconv.ParseInt(parsed.Query().Get("X-Tos-Expires"), 10, 64)
	if err != nil {
		return time.Time{}, errors.New("TOS 预签名地址缺少合法有效期")
	}
	if expiresSeconds < 1 {
		return time.Time{}, errors.New("TOS 预签名地址缺少合法有效期")
	}
	return signedAt.Add(time.Duration(expiresSeconds) * time.Second), nil
}
