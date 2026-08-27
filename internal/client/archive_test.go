package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mcp-minimax-h3/internal/config"
)

// fakeArchiveObjectStore 是归档客户端测试使用的内存对象存储。
type fakeArchiveObjectStore struct {
	// existsResults 保存每次 Exists 调用依次返回的结果。
	existsResults []bool
	// existsCalls 记录对象存在性检查次数。
	existsCalls int
	// putCalls 记录对象上传次数。
	putCalls int
	// bucket 记录最后一次访问的 Bucket。
	bucket string
	// key 记录最后一次访问的对象键。
	key string
	// body 保存上传时实际读取到的内容。
	body string
	// contentLength 保存客户端传递的内容长度。
	contentLength int64
	// putErr 是上传需要返回的固定错误。
	putErr error
}

// archiveRoundTripperFunc 允许测试直接注入下载传输错误。
type archiveRoundTripperFunc func(*http.Request) (*http.Response, error)

// RoundTrip 实现 http.RoundTripper。
func (f archiveRoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// blockingArchiveObjectStore 用于验证归档总超时覆盖 TOS 操作。
type blockingArchiveObjectStore struct{}

// Exists 等待归档上下文结束并返回其错误。
func (*blockingArchiveObjectStore) Exists(ctx context.Context, _, _ string) (bool, error) {
	<-ctx.Done()
	return false, ctx.Err()
}

// Put 不应在存在性检查超时后被调用。
func (*blockingArchiveObjectStore) Put(context.Context, string, string, io.Reader, int64) error {
	return errors.New("unexpected Put call")
}

// Exists 按顺序返回预设的对象存在状态。
func (f *fakeArchiveObjectStore) Exists(_ context.Context, bucket, key string) (bool, error) {
	f.existsCalls++
	f.bucket = bucket
	f.key = key
	index := f.existsCalls - 1
	if index >= len(f.existsResults) {
		index = len(f.existsResults) - 1
	}
	if index < 0 {
		return false, nil
	}
	return f.existsResults[index], nil
}

// Put 读取流式内容并记录上传参数。
func (f *fakeArchiveObjectStore) Put(
	_ context.Context,
	bucket string,
	key string,
	content io.Reader,
	contentLength int64,
) error {
	f.putCalls++
	f.bucket = bucket
	f.key = key
	f.contentLength = contentLength
	data, err := io.ReadAll(content)
	f.body = string(data)
	if err != nil {
		return err
	}
	return f.putErr
}

// TestVideoArchiveClientReusesExistingObject 验证确定性对象已存在时不会再次下载或上传。
func TestVideoArchiveClientReusesExistingObject(t *testing.T) {
	store := &fakeArchiveObjectStore{existsResults: []bool{true}}
	archiveClient := newVideoArchiveClient(testTOSArchiveConfig(), http.DefaultClient, store)
	tosURL, err := archiveClient.Archive(context.Background(), "task-123", "https://expired.example/video.mp4")
	if err != nil {
		t.Fatalf("Archive() error = %v", err)
	}
	if tosURL != "tos://archive-bucket/minimax-h3/archive/task-123.mp4" ||
		store.existsCalls != 1 ||
		store.putCalls != 0 {
		t.Fatalf("tosURL = %q, store = %#v", tosURL, store)
	}
}

// TestVideoArchiveClientStreamsHTTPSVideoToObjectStore 验证 HTTPS 视频响应体直接流入固定 TOS 对象。
func TestVideoArchiveClientStreamsHTTPSVideoToObjectStore(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "video/mp4")
		_, _ = io.WriteString(writer, "video-content")
	}))
	defer server.Close()
	store := &fakeArchiveObjectStore{existsResults: []bool{false}}
	archiveClient := newVideoArchiveClient(testTOSArchiveConfig(), server.Client(), store)
	tosURL, err := archiveClient.Archive(context.Background(), "task-123", server.URL+"/video.mp4")
	if err != nil {
		t.Fatalf("Archive() error = %v", err)
	}
	if tosURL != "tos://archive-bucket/minimax-h3/archive/task-123.mp4" ||
		store.putCalls != 1 ||
		store.body != "video-content" ||
		store.contentLength != int64(len("video-content")) {
		t.Fatalf("tosURL = %q, store = %#v", tosURL, store)
	}
}

// TestVideoArchiveClientRejectsUnsafeSource 验证归档源只能使用不含认证信息的 HTTPS 地址。
func TestVideoArchiveClientRejectsUnsafeSource(t *testing.T) {
	archiveClient := newVideoArchiveClient(
		testTOSArchiveConfig(),
		http.DefaultClient,
		&fakeArchiveObjectStore{},
	)
	for _, sourceURL := range []string{
		"http://example.com/video.mp4",
		"https://user:secret@example.com/video.mp4",
		"file:///tmp/video.mp4",
	} {
		if _, err := archiveClient.Archive(context.Background(), "task-123", sourceURL); err == nil {
			t.Fatalf("Archive(%q) error = nil, want unsafe source error", sourceURL)
		}
	}
}

// TestVideoArchiveClientHidesMalformedSignedURL 验证 URL 解析错误也不会回显完整签名参数。
func TestVideoArchiveClientHidesMalformedSignedURL(t *testing.T) {
	archiveClient := newVideoArchiveClient(
		testTOSArchiveConfig(),
		http.DefaultClient,
		&fakeArchiveObjectStore{},
	)
	_, err := archiveClient.Archive(
		context.Background(),
		"task-123",
		"https://%zz/video.mp4?X-Tos-Signature=secret-value",
	)
	if err == nil {
		t.Fatal("Archive() error = nil, want malformed URL error")
	}
	if strings.Contains(err.Error(), "secret-value") || strings.Contains(err.Error(), "%zz") {
		t.Fatalf("Archive() error exposed malformed signed URL: %v", err)
	}
}

// TestVideoArchiveClientRejectsInvalidTaskID 验证任务 ID 不能影响固定归档前缀之外的对象键。
func TestVideoArchiveClientRejectsInvalidTaskID(t *testing.T) {
	archiveClient := newVideoArchiveClient(
		testTOSArchiveConfig(),
		http.DefaultClient,
		&fakeArchiveObjectStore{},
	)
	if _, err := archiveClient.Archive(
		context.Background(),
		"../other/object",
		"https://example.com/video.mp4",
	); err == nil {
		t.Fatal("Archive() error = nil, want invalid task ID error")
	}
}

// TestVideoArchiveClientRejectsDownloadStatus 验证临时地址失效时不会把错误页面上传到 TOS。
func TestVideoArchiveClientRejectsDownloadStatus(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(writer, "signed url expired")
	}))
	defer server.Close()
	store := &fakeArchiveObjectStore{existsResults: []bool{false}}
	archiveClient := newVideoArchiveClient(testTOSArchiveConfig(), server.Client(), store)
	_, err := archiveClient.Archive(context.Background(), "task-123", server.URL+"/secret?signature=value")
	if err == nil || store.putCalls != 0 {
		t.Fatalf("Archive() error = %v, putCalls = %d", err, store.putCalls)
	}
	if strings.Contains(err.Error(), "signature=value") || strings.Contains(err.Error(), "signed url expired") {
		t.Fatalf("Archive() error exposed signed URL or body: %v", err)
	}
}

// TestVideoArchiveClientHidesSignedURLFromTransportError 验证网络错误不会回显完整MiniMax签名地址。
func TestVideoArchiveClientHidesSignedURLFromTransportError(t *testing.T) {
	downloadClient := &http.Client{Transport: archiveRoundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection reset")
	})}
	archiveClient := newVideoArchiveClient(
		testTOSArchiveConfig(),
		downloadClient,
		&fakeArchiveObjectStore{existsResults: []bool{false}},
	)
	_, err := archiveClient.Archive(
		context.Background(),
		"task-123",
		"https://example.com/video.mp4?X-Tos-Signature=secret-value",
	)
	if err == nil {
		t.Fatal("Archive() error = nil, want transport error")
	}
	if strings.Contains(err.Error(), "secret-value") || strings.Contains(err.Error(), "example.com") {
		t.Fatalf("Archive() error exposed signed URL: %v", err)
	}
}

// TestVideoArchiveClientRejectsKnownOversizedVideo 验证已知 Content-Length 超限时不会开始上传。
func TestVideoArchiveClientRejectsKnownOversizedVideo(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, "123456")
	}))
	defer server.Close()
	cfg := testTOSArchiveConfig()
	cfg.MaxVideoBytes = 5
	store := &fakeArchiveObjectStore{existsResults: []bool{false}}
	archiveClient := newVideoArchiveClient(cfg, server.Client(), store)
	_, err := archiveClient.Archive(context.Background(), "task-123", server.URL)
	if !errors.Is(err, ErrArchiveVideoTooLarge) || store.putCalls != 0 {
		t.Fatalf("Archive() error = %v, putCalls = %d", err, store.putCalls)
	}
}

// TestVideoArchiveClientStopsUnknownOversizedStream 验证未知长度流超过上限后由 Reader 中止上传。
func TestVideoArchiveClientStopsUnknownOversizedStream(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		flusher := writer.(http.Flusher)
		_, _ = io.WriteString(writer, "123")
		flusher.Flush()
		_, _ = io.WriteString(writer, "456")
	}))
	defer server.Close()
	cfg := testTOSArchiveConfig()
	cfg.MaxVideoBytes = 5
	store := &fakeArchiveObjectStore{existsResults: []bool{false}}
	archiveClient := newVideoArchiveClient(cfg, server.Client(), store)
	_, err := archiveClient.Archive(context.Background(), "task-123", server.URL)
	if !errors.Is(err, ErrArchiveVideoTooLarge) || store.putCalls != 1 || store.body != "12345" {
		t.Fatalf("Archive() error = %v, store = %#v", err, store)
	}
}

// TestVideoArchiveClientTreatsConcurrentCreateAsSuccess 验证并发上传冲突后确认对象存在即可复用。
func TestVideoArchiveClientTreatsConcurrentCreateAsSuccess(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, "video")
	}))
	defer server.Close()
	store := &fakeArchiveObjectStore{
		existsResults: []bool{false, true},
		putErr:        ErrArchiveObjectAlreadyExists,
	}
	archiveClient := newVideoArchiveClient(testTOSArchiveConfig(), server.Client(), store)
	tosURL, err := archiveClient.Archive(context.Background(), "task-123", server.URL)
	if err != nil ||
		tosURL != "tos://archive-bucket/minimax-h3/archive/task-123.mp4" ||
		store.existsCalls != 2 {
		t.Fatalf("Archive() tosURL = %q, error = %v, store = %#v", tosURL, err, store)
	}
}

// TestVideoArchiveClientAppliesTotalTimeout 验证配置超时覆盖对象检查、下载和上传整个归档流程。
func TestVideoArchiveClientAppliesTotalTimeout(t *testing.T) {
	cfg := testTOSArchiveConfig()
	cfg.TimeoutSeconds = 1
	archiveClient := newVideoArchiveClient(cfg, http.DefaultClient, &blockingArchiveObjectStore{})
	startedAt := time.Now()
	_, err := archiveClient.Archive(
		context.Background(),
		"task-123",
		"https://example.com/video.mp4",
	)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Archive() error = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(startedAt); elapsed > 2*time.Second {
		t.Fatalf("Archive() elapsed = %v, want bounded total timeout", elapsed)
	}
}

// testTOSArchiveConfig 返回归档客户端单元测试使用的固定配置。
func testTOSArchiveConfig() config.TOSArchiveConfig {
	return config.TOSArchiveConfig{
		Enabled:          true,
		ArchiveOnSuccess: true,
		Endpoint:         "tos-cn-beijing.volces.com",
		Region:           "cn-beijing",
		Bucket:           "archive-bucket",
		Prefix:           "minimax-h3/archive/",
		AccessKey:        "test-access-key",
		SecretKey:        "test-secret-key",
		TimeoutSeconds:   60,
		MaxVideoBytes:    1 << 20,
	}
}
