package client

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// TestTOSVideoUploadURLSignerUsesOfficialPresignedPut 验证官方 TOS SDK 生成绑定上传头的 PUT 预签名地址。
func TestTOSVideoUploadURLSignerUsesOfficialPresignedPut(t *testing.T) {
	signer := NewVideoUploadURLSigner(config.TOSArchiveConfig{
		Endpoint:      "tos-cn-beijing.volces.com",
		Region:        "cn-beijing",
		Bucket:        "archive-bucket",
		AccessKey:     "test-access-key",
		SecretKey:     "test-secret-key",
		SecurityToken: "test-security-token",
	})
	signature, err := signer.Sign(context.Background(), models.VideoUploadSignInput{
		ObjectKey:      "minimax-h3/uploads/upload-test.mp4",
		ContentLength:  42,
		ContentType:    "video/mp4",
		ExpiresSeconds: 3600,
	})
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	parsed, err := url.Parse(signature.UploadURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	if parsed.Scheme != "https" ||
		parsed.Host != "archive-bucket.tos-cn-beijing.volces.com" ||
		parsed.Path != "/minimax-h3/uploads/upload-test.mp4" ||
		parsed.Query().Get("X-Tos-Expires") != "3600" ||
		!strings.Contains(parsed.Query().Get("X-Tos-SignedHeaders"), "content-length") ||
		!strings.Contains(parsed.Query().Get("X-Tos-SignedHeaders"), "x-tos-forbid-overwrite") {
		t.Fatalf("signed URL = %q", signature.UploadURL)
	}
	if signature.Headers["Content-Length"] != "42" ||
		signature.Headers["Content-Type"] != "video/mp4" ||
		signature.Headers["X-Tos-Forbid-Overwrite"] != "true" {
		t.Fatalf("signed headers = %#v", signature.Headers)
	}
	signedAt, err := time.Parse("20060102T150405Z", parsed.Query().Get("X-Tos-Date"))
	if err != nil {
		t.Fatalf("time.Parse(X-Tos-Date) error = %v", err)
	}
	if !signature.ExpiresAt.Equal(signedAt.Add(time.Hour)) {
		t.Fatalf("ExpiresAt = %s, want %s", signature.ExpiresAt, signedAt.Add(time.Hour))
	}
}
