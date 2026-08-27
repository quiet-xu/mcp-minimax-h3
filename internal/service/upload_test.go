package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// fakeVideoUploadURLSigner 是上传 URL 服务测试使用的可观察签名器。
type fakeVideoUploadURLSigner struct {
	// calls 记录签名调用次数。
	calls int
	// input 保存最近一次签名输入。
	input models.VideoUploadSignInput
	// signature 是签名成功时返回的固定结果。
	signature models.VideoUploadSignature
	// err 是签名时返回的固定错误。
	err error
}

// Sign 记录签名输入并返回预设结果。
func (f *fakeVideoUploadURLSigner) Sign(
	_ context.Context,
	input models.VideoUploadSignInput,
) (models.VideoUploadSignature, error) {
	f.calls++
	f.input = input
	return f.signature, f.err
}

// TestCreateVideoUploadURLBuildsRestrictedRandomObject 验证服务只在固定前缀下签发带大小和类型约束的随机对象。
func TestCreateVideoUploadURLBuildsRestrictedRandomObject(t *testing.T) {
	fixedNow := time.Date(2026, time.August, 17, 10, 0, 0, 0, time.UTC)
	signer := &fakeVideoUploadURLSigner{signature: models.VideoUploadSignature{
		UploadURL: "https://archive-bucket.tos-cn-beijing.volces.com/signed",
		ExpiresAt: fixedNow.Add(time.Hour),
		Headers: map[string]string{
			"Content-Length":         "42",
			"Content-Type":           "video/mp4",
			"X-Tos-Forbid-Overwrite": "true",
		},
	}}
	service := newVideoUploadURLService(
		testVideoUploadConfig(),
		signer,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		bytes.NewReader([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}),
	)

	output, err := service.CreateVideoUploadURL(context.Background(), models.CreateVideoUploadURLInput{
		FileName:      "source.mp4",
		ContentLength: 42,
	})
	if err != nil {
		t.Fatalf("CreateVideoUploadURL() error = %v", err)
	}
	wantKey := "minimax-h3/uploads/upload-000102030405060708090a0b.mp4"
	if signer.calls != 1 ||
		signer.input.ObjectKey != wantKey ||
		signer.input.ContentLength != 42 ||
		signer.input.ContentType != "video/mp4" ||
		signer.input.ExpiresSeconds != 3600 {
		t.Fatalf("signer = %#v", signer)
	}
	if output.HTTPMethod != "PUT" ||
		output.UploadURL != signer.signature.UploadURL ||
		output.ObjectKey != wantKey ||
		output.TOSURL != "tos://archive-bucket/"+wantKey ||
		!output.ExpiresAt.Equal(fixedNow.Add(time.Hour)) ||
		output.Headers["X-Tos-Forbid-Overwrite"] != "true" {
		t.Fatalf("output = %#v", output)
	}
}

// TestCreateVideoUploadURLRejectsUnsafeOrOversizedInput 验证非法文件名、格式、类型和大小不会获得上传权限。
func TestCreateVideoUploadURLRejectsUnsafeOrOversizedInput(t *testing.T) {
	testCases := []models.CreateVideoUploadURLInput{
		{},
		{FileName: "../source.mp4", ContentLength: 1},
		{FileName: "source.exe", ContentLength: 1},
		{FileName: "source.mp4", ContentLength: 0},
		{FileName: "source.mp4", ContentLength: 101},
		{FileName: "source.mp4", ContentLength: 1, ContentType: "video/webm"},
	}
	for _, input := range testCases {
		signer := &fakeVideoUploadURLSigner{}
		service := newVideoUploadURLService(
			testVideoUploadConfig(),
			signer,
			slog.New(slog.NewTextHandler(io.Discard, nil)),
			bytes.NewReader(make([]byte, 12)),
		)
		if _, err := service.CreateVideoUploadURL(context.Background(), input); err == nil {
			t.Fatalf("CreateVideoUploadURL(%#v) error = nil, want validation error", input)
		}
		if signer.calls != 0 {
			t.Fatalf("CreateVideoUploadURL(%#v) signer calls = %d, want 0", input, signer.calls)
		}
	}
}

// TestCreateVideoUploadURLReturnsSigningFailure 验证官方 SDK 签名失败时不会返回半成品上传地址。
func TestCreateVideoUploadURLReturnsSigningFailure(t *testing.T) {
	signer := &fakeVideoUploadURLSigner{err: errors.New("sign failed")}
	service := newVideoUploadURLService(
		testVideoUploadConfig(),
		signer,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		bytes.NewReader(make([]byte, 12)),
	)
	output, err := service.CreateVideoUploadURL(context.Background(), models.CreateVideoUploadURLInput{
		FileName:      "source.webm",
		ContentLength: 1,
	})
	if err == nil || output.UploadURL != "" {
		t.Fatalf("output = %#v, error = %v", output, err)
	}
}

// TestCreateImageUploadURLBuildsRestrictedRandomObject 验证图片工具只在固定图片前缀下签发受限随机对象。
func TestCreateImageUploadURLBuildsRestrictedRandomObject(t *testing.T) {
	fixedNow := time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC)
	signer := &fakeVideoUploadURLSigner{signature: models.VideoUploadSignature{
		UploadURL: "https://archive-bucket.tos-cn-beijing.volces.com/signed-image",
		ExpiresAt: fixedNow.Add(time.Hour),
		Headers: map[string]string{
			"Content-Length":         "42",
			"Content-Type":           "image/png",
			"X-Tos-Forbid-Overwrite": "true",
		},
	}}
	service := newVideoUploadURLService(
		testVideoUploadConfig(),
		signer,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		bytes.NewReader([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}),
	)

	output, err := service.CreateImageUploadURL(context.Background(), models.CreateImageUploadURLInput{
		FileName:      "first-frame.png",
		ContentLength: 42,
	})
	if err != nil {
		t.Fatalf("CreateImageUploadURL() error = %v", err)
	}
	wantKey := "minimax-h3/images/upload-000102030405060708090a0b.png"
	if signer.calls != 1 ||
		signer.input.ObjectKey != wantKey ||
		signer.input.ContentLength != 42 ||
		signer.input.ContentType != "image/png" ||
		signer.input.ExpiresSeconds != 3600 {
		t.Fatalf("signer = %#v", signer)
	}
	if output.HTTPMethod != "PUT" ||
		output.UploadURL != signer.signature.UploadURL ||
		output.ObjectKey != wantKey ||
		output.TOSURL != "tos://archive-bucket/"+wantKey ||
		output.PermanentURL != "https://archive-bucket.tos-cn-beijing.volces.com/"+wantKey ||
		!output.ExpiresAt.Equal(fixedNow.Add(time.Hour)) ||
		output.Headers["X-Tos-Forbid-Overwrite"] != "true" {
		t.Fatalf("output = %#v", output)
	}
}

// TestCreateImageUploadURLSupportsMiniMaxH3Formats 验证图片工具接受 MiniMax-H3 支持的图片格式与 MIME。
func TestCreateImageUploadURLSupportsMiniMaxH3Formats(t *testing.T) {
	testCases := []struct {
		fileName    string
		contentType string
	}{
		{fileName: "a.jpg", contentType: "image/jpeg"},
		{fileName: "a.jpeg", contentType: "image/jpeg"},
		{fileName: "a.png", contentType: "image/png"},
		{fileName: "a.webp", contentType: "image/webp"},
		{fileName: "a.heic", contentType: "image/heic"},
		{fileName: "a.heif", contentType: "image/heif"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.fileName, func(t *testing.T) {
			signer := &fakeVideoUploadURLSigner{signature: models.VideoUploadSignature{}}
			service := newVideoUploadURLService(
				testVideoUploadConfig(),
				signer,
				slog.New(slog.NewTextHandler(io.Discard, nil)),
				bytes.NewReader(make([]byte, 12)),
			)
			_, err := service.CreateImageUploadURL(context.Background(), models.CreateImageUploadURLInput{
				FileName:      testCase.fileName,
				ContentLength: 1,
				ContentType:   testCase.contentType,
			})
			if err != nil || signer.input.ContentType != testCase.contentType {
				t.Fatalf("error = %v, signer = %#v", err, signer)
			}
		})
	}
}

// TestCreateImageUploadURLRejectsUnsafeOrOversizedInput 验证非法图片元信息不会获得上传权限。
func TestCreateImageUploadURLRejectsUnsafeOrOversizedInput(t *testing.T) {
	testCases := []models.CreateImageUploadURLInput{
		{},
		{FileName: "../first.png", ContentLength: 1},
		{FileName: "first.svg", ContentLength: 1},
		{FileName: "first.png", ContentLength: 0},
		{FileName: "first.png", ContentLength: 31},
		{FileName: "first.png", ContentLength: 1, ContentType: "image/jpeg"},
	}
	for _, input := range testCases {
		signer := &fakeVideoUploadURLSigner{}
		cfg := testVideoUploadConfig()
		cfg.MaxImageBytes = 30
		service := newVideoUploadURLService(
			cfg,
			signer,
			slog.New(slog.NewTextHandler(io.Discard, nil)),
			bytes.NewReader(make([]byte, 12)),
		)
		if _, err := service.CreateImageUploadURL(context.Background(), input); err == nil {
			t.Fatalf("CreateImageUploadURL(%#v) error = nil, want validation error", input)
		}
		if signer.calls != 0 {
			t.Fatalf("CreateImageUploadURL(%#v) signer calls = %d, want 0", input, signer.calls)
		}
	}
}

// TestCreateAudioUploadURLBuildsRestrictedRandomObject 验证音频工具只在固定音频前缀下签发受限随机对象。
func TestCreateAudioUploadURLBuildsRestrictedRandomObject(t *testing.T) {
	fixedNow := time.Date(2026, time.August, 23, 10, 0, 0, 0, time.UTC)
	signer := &fakeVideoUploadURLSigner{signature: models.VideoUploadSignature{
		UploadURL: "https://archive-bucket.tos-cn-beijing.volces.com/signed-audio",
		ExpiresAt: fixedNow.Add(time.Hour),
		Headers: map[string]string{
			"Content-Length":         "42",
			"Content-Type":           "audio/mpeg",
			"X-Tos-Forbid-Overwrite": "true",
		},
	}}
	service := newVideoUploadURLService(
		testVideoUploadConfig(),
		signer,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		bytes.NewReader([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}),
	)

	output, err := service.CreateAudioUploadURL(context.Background(), models.CreateAudioUploadURLInput{
		FileName:      "reference.mp3",
		ContentLength: 42,
	})
	if err != nil {
		t.Fatalf("CreateAudioUploadURL() error = %v", err)
	}
	wantKey := "minimax-h3/audio/upload-000102030405060708090a0b.mp3"
	if signer.calls != 1 ||
		signer.input.ObjectKey != wantKey ||
		signer.input.ContentLength != 42 ||
		signer.input.ContentType != "audio/mpeg" ||
		signer.input.ExpiresSeconds != 3600 {
		t.Fatalf("signer = %#v", signer)
	}
	if output.HTTPMethod != "PUT" ||
		output.UploadURL != signer.signature.UploadURL ||
		output.ObjectKey != wantKey ||
		output.TOSURL != "tos://archive-bucket/"+wantKey ||
		output.PermanentURL != "https://archive-bucket.tos-cn-beijing.volces.com/"+wantKey ||
		!output.ExpiresAt.Equal(fixedNow.Add(time.Hour)) ||
		output.Headers["X-Tos-Forbid-Overwrite"] != "true" {
		t.Fatalf("output = %#v", output)
	}
}

// TestCreateAudioUploadURLSupportsMiniMaxH3Formats 验证音频工具接受 MiniMax-H3 支持的 MP3 和 WAV MIME。
func TestCreateAudioUploadURLSupportsMiniMaxH3Formats(t *testing.T) {
	testCases := []struct {
		fileName    string
		contentType string
		wantType    string
	}{
		{fileName: "a.mp3", wantType: "audio/mpeg"},
		{fileName: "a.mp3", contentType: "audio/mpeg", wantType: "audio/mpeg"},
		{fileName: "a.mp3", contentType: "audio/mp3", wantType: "audio/mp3"},
		{fileName: "a.wav", contentType: "audio/wav", wantType: "audio/wav"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.fileName+"/"+testCase.contentType, func(t *testing.T) {
			signer := &fakeVideoUploadURLSigner{signature: models.VideoUploadSignature{}}
			service := newVideoUploadURLService(
				testVideoUploadConfig(),
				signer,
				slog.New(slog.NewTextHandler(io.Discard, nil)),
				bytes.NewReader(make([]byte, 12)),
			)
			_, err := service.CreateAudioUploadURL(context.Background(), models.CreateAudioUploadURLInput{
				FileName:      testCase.fileName,
				ContentLength: 1,
				ContentType:   testCase.contentType,
			})
			if err != nil || signer.input.ContentType != testCase.wantType {
				t.Fatalf("error = %v, signer = %#v", err, signer)
			}
		})
	}
}

// TestCreateAudioUploadURLRejectsUnsafeOrOversizedInput 验证非法音频元信息不会获得上传权限。
func TestCreateAudioUploadURLRejectsUnsafeOrOversizedInput(t *testing.T) {
	testCases := []models.CreateAudioUploadURLInput{
		{},
		{FileName: "../reference.mp3", ContentLength: 1},
		{FileName: "reference.aac", ContentLength: 1},
		{FileName: "reference.mp3", ContentLength: 0},
		{FileName: "reference.mp3", ContentLength: 16},
		{FileName: "reference.wav", ContentLength: 1, ContentType: "audio/mpeg"},
	}
	for _, input := range testCases {
		signer := &fakeVideoUploadURLSigner{}
		cfg := testVideoUploadConfig()
		cfg.MaxAudioBytes = 15
		service := newVideoUploadURLService(
			cfg,
			signer,
			slog.New(slog.NewTextHandler(io.Discard, nil)),
			bytes.NewReader(make([]byte, 12)),
		)
		if _, err := service.CreateAudioUploadURL(context.Background(), input); err == nil {
			t.Fatalf("CreateAudioUploadURL(%#v) error = nil, want validation error", input)
		}
		if signer.calls != 0 {
			t.Fatalf("CreateAudioUploadURL(%#v) signer calls = %d, want 0", input, signer.calls)
		}
	}
}

// testVideoUploadConfig 返回上传 URL 服务测试使用的受限 TOS 配置。
func testVideoUploadConfig() config.TOSArchiveConfig {
	return config.TOSArchiveConfig{
		Enabled:                 true,
		Endpoint:                "tos-cn-beijing.volces.com",
		Bucket:                  "archive-bucket",
		UploadPrefix:            "minimax-h3/uploads/",
		ImageUploadPrefix:       "minimax-h3/images/",
		AudioUploadPrefix:       "minimax-h3/audio/",
		UploadURLExpiresSeconds: 3600,
		MaxVideoBytes:           100,
		MaxImageBytes:           100,
		MaxAudioBytes:           100,
	}
}
