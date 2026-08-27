package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"mcp-minimax-h3/internal/client"
	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

var videoUploadContentTypes = map[string]string{
	".mp4": "video/mp4",
	".mov": "video/quicktime",
}

var imageUploadContentTypes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".heic": "image/heic",
	".heif": "image/heif",
}

var audioUploadContentTypes = map[string][]string{
	".mp3": {"audio/mpeg", "audio/mp3"},
	".wav": {"audio/wav"},
}

var audioUploadDefaultContentTypes = map[string]string{
	".mp3": "audio/mpeg",
	".wav": "audio/wav",
}

// VideoUploadURLService 负责校验视频、图片或音频元信息并生成固定 TOS 前缀下的临时上传权限。
type VideoUploadURLService struct {
	// cfg 保存 Bucket、媒体上传前缀、有效期和大小上限。
	cfg config.TOSArchiveConfig
	// signer 使用官方 TOS SDK 对受控对象和请求头签名。
	signer client.VideoUploadURLSigner
	// log 记录输入校验、随机数和官方 SDK 错误。
	log *slog.Logger
	// random 提供不可预测的对象名随机字节，测试可注入固定内容。
	random io.Reader
}

// NewVideoUploadURLService 创建生产环境使用的视频上传 URL 服务。
func NewVideoUploadURLService(
	cfg config.TOSArchiveConfig,
	signer client.VideoUploadURLSigner,
	logger *slog.Logger,
) *VideoUploadURLService {
	return newVideoUploadURLService(cfg, signer, logger, rand.Reader)
}

// newVideoUploadURLService 使用可注入随机源创建服务，供同包测试验证稳定对象名。
func newVideoUploadURLService(
	cfg config.TOSArchiveConfig,
	signer client.VideoUploadURLSigner,
	logger *slog.Logger,
	random io.Reader,
) *VideoUploadURLService {
	if signer == nil {
		panic("service: VideoUploadURLSigner 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &VideoUploadURLService{cfg: cfg, signer: signer, log: logger, random: random}
}

// CreateVideoUploadURL 返回绑定单个随机对象、准确大小和视频类型的短期 PUT 地址。
func (s *VideoUploadURLService) CreateVideoUploadURL(
	ctx context.Context,
	input models.CreateVideoUploadURLInput,
) (models.CreateVideoUploadURLOutput, error) {
	fileName := strings.TrimSpace(input.FileName)
	if fileName == "" || len(fileName) > 255 || strings.ContainsAny(fileName, "/\\\x00") {
		err := errors.New("file_name 必须是不含路径且不超过 255 字节的视频文件名")
		s.log.Error(err.Error())
		return models.CreateVideoUploadURLOutput{}, err
	}
	extension := strings.ToLower(filepath.Ext(fileName))
	contentType, supported := videoUploadContentTypes[extension]
	if !supported {
		err := errors.New("file_name 仅支持 MiniMax-H3 接受的 .mp4 或 .mov")
		s.log.Error(err.Error())
		return models.CreateVideoUploadURLOutput{}, err
	}
	if input.ContentLength < 1 || input.ContentLength > s.cfg.MaxVideoBytes {
		err := errors.New("content_length 必须大于 0 且不能超过服务端视频大小上限")
		s.log.Error(err.Error())
		return models.CreateVideoUploadURLOutput{}, err
	}
	if requestedType := strings.ToLower(strings.TrimSpace(input.ContentType)); requestedType != "" {
		if requestedType != contentType {
			err := errors.New("content_type 必须与 file_name 扩展名匹配")
			s.log.Error(err.Error())
			return models.CreateVideoUploadURLOutput{}, err
		}
		contentType = requestedType
	}

	randomBytes := make([]byte, 12)
	if _, err := io.ReadFull(s.random, randomBytes); err != nil {
		s.log.Error(err.Error())
		return models.CreateVideoUploadURLOutput{}, err
	}
	objectKey := s.cfg.UploadPrefix + "upload-" + hex.EncodeToString(randomBytes) + extension
	signature, err := s.signer.Sign(ctx, models.VideoUploadSignInput{
		ObjectKey:      objectKey,
		ContentLength:  input.ContentLength,
		ContentType:    contentType,
		ExpiresSeconds: s.cfg.UploadURLExpiresSeconds,
	})
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateVideoUploadURLOutput{}, err
	}
	return models.CreateVideoUploadURLOutput{
		HTTPMethod:   http.MethodPut,
		UploadURL:    signature.UploadURL,
		Headers:      signature.Headers,
		TOSURL:       "tos://" + s.cfg.Bucket + "/" + objectKey,
		PermanentURL: permanentTOSObjectURL(s.cfg, objectKey),
		ObjectKey:    objectKey,
		ExpiresAt:    signature.ExpiresAt,
	}, nil
}

// CreateImageUploadURL 返回绑定单个随机对象、准确大小和图片类型的短期 PUT 地址。
func (s *VideoUploadURLService) CreateImageUploadURL(
	ctx context.Context,
	input models.CreateImageUploadURLInput,
) (models.CreateImageUploadURLOutput, error) {
	fileName := strings.TrimSpace(input.FileName)
	if fileName == "" || len(fileName) > 255 || strings.ContainsAny(fileName, "/\\\x00") {
		err := errors.New("file_name 必须是不含路径且不超过 255 字节的图片文件名")
		s.log.Error(err.Error())
		return models.CreateImageUploadURLOutput{}, err
	}
	extension := strings.ToLower(filepath.Ext(fileName))
	contentType, supported := imageUploadContentTypes[extension]
	if !supported {
		err := errors.New("file_name 仅支持 MiniMax-H3 接受的 .jpg、.jpeg、.png、.webp、.heic 或 .heif")
		s.log.Error(err.Error())
		return models.CreateImageUploadURLOutput{}, err
	}
	if input.ContentLength < 1 || input.ContentLength > s.cfg.MaxImageBytes {
		err := errors.New("content_length 必须大于 0 且不能超过服务端图片大小上限")
		s.log.Error(err.Error())
		return models.CreateImageUploadURLOutput{}, err
	}
	if requestedType := strings.ToLower(strings.TrimSpace(input.ContentType)); requestedType != "" {
		if requestedType != contentType {
			err := errors.New("content_type 必须与 file_name 扩展名匹配")
			s.log.Error(err.Error())
			return models.CreateImageUploadURLOutput{}, err
		}
		contentType = requestedType
	}

	randomBytes := make([]byte, 12)
	if _, err := io.ReadFull(s.random, randomBytes); err != nil {
		s.log.Error(err.Error())
		return models.CreateImageUploadURLOutput{}, err
	}
	objectKey := s.cfg.ImageUploadPrefix + "upload-" + hex.EncodeToString(randomBytes) + extension
	signature, err := s.signer.Sign(ctx, models.UploadSignInput{
		ObjectKey:      objectKey,
		ContentLength:  input.ContentLength,
		ContentType:    contentType,
		ExpiresSeconds: s.cfg.UploadURLExpiresSeconds,
	})
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateImageUploadURLOutput{}, err
	}
	return models.CreateImageUploadURLOutput{
		HTTPMethod:   http.MethodPut,
		UploadURL:    signature.UploadURL,
		Headers:      signature.Headers,
		TOSURL:       "tos://" + s.cfg.Bucket + "/" + objectKey,
		PermanentURL: permanentTOSObjectURL(s.cfg, objectKey),
		ObjectKey:    objectKey,
		ExpiresAt:    signature.ExpiresAt,
	}, nil
}

// CreateAudioUploadURL 返回绑定单个随机对象、准确大小和音频类型的短期 PUT 地址。
func (s *VideoUploadURLService) CreateAudioUploadURL(
	ctx context.Context,
	input models.CreateAudioUploadURLInput,
) (models.CreateAudioUploadURLOutput, error) {
	fileName := strings.TrimSpace(input.FileName)
	if fileName == "" || len(fileName) > 255 || strings.ContainsAny(fileName, "/\\\x00") {
		err := errors.New("file_name 必须是不含路径且不超过 255 字节的音频文件名")
		s.log.Error(err.Error())
		return models.CreateAudioUploadURLOutput{}, err
	}
	extension := strings.ToLower(filepath.Ext(fileName))
	allowedContentTypes, supported := audioUploadContentTypes[extension]
	if !supported {
		err := errors.New("file_name 仅支持 .mp3 或 .wav")
		s.log.Error(err.Error())
		return models.CreateAudioUploadURLOutput{}, err
	}
	if input.ContentLength < 1 || input.ContentLength > s.cfg.MaxAudioBytes {
		err := errors.New("content_length 必须大于 0 且不能超过服务端音频大小上限")
		s.log.Error(err.Error())
		return models.CreateAudioUploadURLOutput{}, err
	}
	contentType := audioUploadDefaultContentTypes[extension]
	if requestedType := strings.ToLower(strings.TrimSpace(input.ContentType)); requestedType != "" {
		if !containsString(allowedContentTypes, requestedType) {
			err := errors.New("content_type 必须与 file_name 扩展名匹配")
			s.log.Error(err.Error())
			return models.CreateAudioUploadURLOutput{}, err
		}
		contentType = requestedType
	}

	randomBytes := make([]byte, 12)
	if _, err := io.ReadFull(s.random, randomBytes); err != nil {
		s.log.Error(err.Error())
		return models.CreateAudioUploadURLOutput{}, err
	}
	objectKey := s.cfg.AudioUploadPrefix + "upload-" + hex.EncodeToString(randomBytes) + extension
	signature, err := s.signer.Sign(ctx, models.UploadSignInput{
		ObjectKey:      objectKey,
		ContentLength:  input.ContentLength,
		ContentType:    contentType,
		ExpiresSeconds: s.cfg.UploadURLExpiresSeconds,
	})
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateAudioUploadURLOutput{}, err
	}
	return models.CreateAudioUploadURLOutput{
		HTTPMethod:   http.MethodPut,
		UploadURL:    signature.UploadURL,
		Headers:      signature.Headers,
		TOSURL:       "tos://" + s.cfg.Bucket + "/" + objectKey,
		PermanentURL: permanentTOSObjectURL(s.cfg, objectKey),
		ObjectKey:    objectKey,
		ExpiresAt:    signature.ExpiresAt,
	}, nil
}

// containsString 判断候选列表是否包含指定字符串，用于限制同一扩展名允许的 MIME 别名。
func containsString(candidates []string, target string) bool {
	for _, candidate := range candidates {
		if candidate == target {
			return true
		}
	}
	return false
}

// permanentTOSObjectURL 构造不随上传签名过期的 HTTPS 对象地址，读取权限仍由 Bucket 策略控制。
func permanentTOSObjectURL(cfg config.TOSArchiveConfig, objectKey string) string {
	return (&url.URL{
		Scheme: "https",
		Host:   strings.TrimSpace(cfg.Bucket) + "." + strings.TrimSpace(cfg.Endpoint),
		Path:   "/" + objectKey,
	}).String()
}
