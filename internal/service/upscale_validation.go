package service

import (
	"net/url"
	"strings"

	"mcp-minimax-h3/internal/models"
)

// validateVideoUpscaleInput 对视频超分输入和服务端 TOS 输出目录执行无网络预检。
func validateVideoUpscaleInput(
	input models.VideoUpscaleTaskInput,
	outputTOSPath string,
) models.ValidateVideoUpscaleTaskOutput {
	issues := make([]models.ValidationIssue, 0)
	add := func(field, code, message string) {
		issues = append(issues, models.ValidationIssue{Field: field, Code: code, Message: message})
	}

	validateUpscaleVideoURL(input.VideoURL, add)
	targetWidth, targetHeight := upscaleTargetDimensions(input.Resolution, add)
	validateUpscaleOutputPath(outputTOSPath, add)

	return models.ValidateVideoUpscaleTaskOutput{
		Valid:         len(issues) == 0,
		Issues:        issues,
		TargetWidth:   targetWidth,
		TargetHeight:  targetHeight,
		OutputTOSPath: strings.TrimSpace(outputTOSPath),
		PreserveAudio: true,
		QualityMode:   models.VideoUpscaleQualityCompatible,
	}
}

// validateUpscaleVideoURL 校验 LAS 支持的公网 HTTP(S) 或 TOS 视频地址格式。
func validateUpscaleVideoURL(value string, add func(string, string, string)) {
	value = strings.TrimSpace(value)
	if value == "" {
		add("video_url", "required", "video_url 不能为空")
		return
	}
	parsed, err := url.Parse(value)
	if err != nil {
		add("video_url", "invalid_url", "video_url 必须是合法 URL")
		return
	}
	switch parsed.Scheme {
	case "http", "https":
		if parsed.Host == "" || parsed.User != nil {
			add("video_url", "invalid_url", "HTTP(S) video_url 必须包含主机且不能包含认证信息")
		}
	case "tos":
		if parsed.Host == "" || strings.Trim(parsed.Path, "/") == "" ||
			parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			add("video_url", "invalid_tos_url", "TOS video_url 必须包含 Bucket 和对象 Key")
		}
	default:
		add("video_url", "unsupported_scheme", "video_url 仅支持 http、https 或 tos")
	}
}

// upscaleTargetDimensions 将公开清晰度档位映射为 LAS 请求使用的固定宽高。
func upscaleTargetDimensions(
	resolution string,
	add func(string, string, string),
) (int, int) {
	switch strings.TrimSpace(resolution) {
	case models.VideoUpscaleResolution1080P:
		return 1920, 1080
	case models.VideoUpscaleResolution4K:
		return 3840, 2160
	default:
		add("resolution", "unsupported_value", "resolution 仅支持 1080p 或 4k")
		return 0, 0
	}
}

// validateUpscaleOutputPath 校验服务端固定输出目录满足 LAS 的 TOS 目录要求。
func validateUpscaleOutputPath(value string, add func(string, string, string)) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme != "tos" || parsed.Host == "" ||
		strings.Trim(parsed.Path, "/") == "" || !strings.HasSuffix(parsed.Path, "/") ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		add("output_tos_path", "invalid_tos_directory", "服务端 output_tos_path 必须是以 / 结尾的 TOS 目录")
	}
}
