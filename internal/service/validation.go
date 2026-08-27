package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"mcp-minimax-h3/internal/models"
)

const maxMiniMaxRequestBytes = 64 << 20

var supportedRatios = map[string]struct{}{
	"adaptive": {}, "21:9": {}, "16:9": {}, "4:3": {}, "1:1": {}, "3:4": {}, "9:16": {},
}

// validateCreateInput 对 MiniMax-H3 创建参数执行无副作用本地预检。
func validateCreateInput(input models.CreateVideoTaskInput) models.ValidateVideoTaskOutput {
	issues := make([]models.ValidationIssue, 0)
	if input.Model != models.MiniMaxH3ModelID {
		issues = appendIssue(issues, "model", "unsupported_model", "model 仅支持 MiniMax-H3")
	}
	if input.Resolution != "768P" && input.Resolution != "2K" {
		issues = appendIssue(issues, "resolution", "unsupported_value", "resolution 必填且仅支持 768P 或 2K")
	}
	if input.Duration < 4 || input.Duration > 15 {
		issues = appendIssue(issues, "duration", "out_of_range", "duration 必须是 4 至 15 的整数")
	}
	if input.Ratio != nil {
		if _, ok := supportedRatios[*input.Ratio]; !ok {
			issues = appendIssue(issues, "ratio", "unsupported_value", "ratio 仅支持 adaptive、21:9、16:9、4:3、1:1、3:4 或 9:16")
		}
	}
	if len(input.Content) == 0 {
		issues = appendIssue(issues, "content", "required", "content 至少需要一个文本项")
	}

	textCount := 0
	imageCount := 0
	referenceImageCount := 0
	videoCount := 0
	audioCount := 0
	firstFrameCount := 0
	lastFrameCount := 0
	hasFrameScene := false
	hasReferenceScene := false
	for index, item := range input.Content {
		field := fmt.Sprintf("content[%d]", index)
		switch item.Type {
		case "text":
			textCount++
			if item.Text == nil || strings.TrimSpace(*item.Text) == "" {
				issues = appendIssue(issues, field+".text", "required", "text 项必须包含非空提示词")
			}
			if item.Role != nil || item.ImageURL != nil || item.VideoURL != nil || item.AudioURL != nil {
				issues = appendIssue(issues, field, "unexpected_field", "text 项只能包含 type 和 text")
			}
		case "image_url":
			imageCount++
			if item.Text != nil || item.VideoURL != nil || item.AudioURL != nil {
				issues = appendIssue(issues, field, "unexpected_field", "image_url 项只能包含 image_url 和可选 role")
			}
			if item.ImageURL == nil {
				issues = appendIssue(issues, field+".image_url", "required", "image_url 项必须包含地址对象")
			} else {
				issues = append(issues, validateMediaURL(field+".image_url.url", item.ImageURL.URL, true, []string{"image/jpeg", "image/png", "image/webp", "image/heic", "image/heif"})...)
			}
			role := stringValue(item.Role)
			switch role {
			case "", "first_frame":
				hasFrameScene = true
				firstFrameCount++
			case "last_frame":
				hasFrameScene = true
				lastFrameCount++
			case "reference_image":
				hasReferenceScene = true
				referenceImageCount++
			default:
				issues = appendIssue(issues, field+".role", "unsupported_role", "图片 role 仅支持 first_frame、last_frame、reference_image 或省略")
			}
		case "video_url":
			videoCount++
			hasReferenceScene = true
			if item.Text != nil || item.ImageURL != nil || item.AudioURL != nil {
				issues = appendIssue(issues, field, "unexpected_field", "video_url 项只能包含 video_url 和 role")
			}
			if item.VideoURL == nil {
				issues = appendIssue(issues, field+".video_url", "required", "video_url 项必须包含地址对象")
			} else {
				issues = append(issues, validateMediaURL(field+".video_url.url", item.VideoURL.URL, false, nil)...)
			}
			if stringValue(item.Role) != "reference_video" {
				issues = appendIssue(issues, field+".role", "unsupported_role", "视频 role 必须是 reference_video")
			}
		case "audio_url":
			audioCount++
			hasReferenceScene = true
			if item.Text != nil || item.ImageURL != nil || item.VideoURL != nil {
				issues = appendIssue(issues, field, "unexpected_field", "audio_url 项只能包含 audio_url 和 role")
			}
			if item.AudioURL == nil {
				issues = appendIssue(issues, field+".audio_url", "required", "audio_url 项必须包含地址对象")
			} else {
				issues = append(issues, validateMediaURL(field+".audio_url.url", item.AudioURL.URL, true, []string{"audio/wav", "audio/x-wav", "audio/mpeg", "audio/mp3"})...)
			}
			if stringValue(item.Role) != "reference_audio" {
				issues = appendIssue(issues, field+".role", "unsupported_role", "音频 role 必须是 reference_audio")
			}
		default:
			issues = appendIssue(issues, field+".type", "unsupported_type", "type 仅支持 text、image_url、video_url 或 audio_url")
		}
	}
	if textCount != 1 {
		issues = appendIssue(issues, "content", "invalid_text_count", "每次请求必须且只能包含一个非空 text 项")
	}
	if hasFrameScene && hasReferenceScene {
		issues = appendIssue(issues, "content", "mixed_generation_scenes", "首尾帧图生视频不能与多模态参考生视频混用")
	}
	if firstFrameCount > 1 || lastFrameCount > 1 {
		issues = appendIssue(issues, "content", "too_many_frames", "首帧和尾帧图片各最多一张")
	}
	if referenceImageCount > 9 {
		issues = appendIssue(issues, "content", "too_many_reference_images", "参考图片最多 9 张")
	}
	if videoCount > 3 {
		issues = appendIssue(issues, "content", "too_many_reference_videos", "参考视频最多 3 个")
	}
	if audioCount > 3 {
		issues = appendIssue(issues, "content", "too_many_reference_audios", "参考音频最多 3 个")
	}
	if !hasFrameScene && !hasReferenceScene && imageCount == 0 && (input.Ratio == nil || *input.Ratio == "adaptive") {
		issues = appendIssue(issues, "ratio", "required", "文生视频必须指定具体 ratio，不能省略或使用 adaptive")
	}
	if data, err := json.Marshal(input); err == nil && len(data) > maxMiniMaxRequestBytes {
		issues = appendIssue(issues, "content", "request_too_large", "请求体不能超过 64 MB，大文件请使用公网 URL")
	}
	return models.ValidateVideoTaskOutput{Valid: len(issues) == 0, Issues: issues}
}

// validateMediaURL 校验媒体地址协议和可选 data URL MIME/Base64 格式。
func validateMediaURL(field string, rawURL string, allowData bool, dataMIMEs []string) []models.ValidationIssue {
	issues := make([]models.ValidationIssue, 0)
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return appendIssue(issues, field, "required", "媒体地址不能为空")
	}
	if strings.HasPrefix(rawURL, "data:") {
		if !allowData {
			return appendIssue(issues, field, "unsupported_url", "该媒体类型不支持 data URL，请使用公网 HTTP(S) URL")
		}
		comma := strings.IndexByte(rawURL, ',')
		if comma < 0 || !strings.HasSuffix(rawURL[:comma], ";base64") {
			return appendIssue(issues, field, "invalid_data_url", "data URL 必须使用 Base64 编码")
		}
		mime := strings.TrimSuffix(strings.TrimPrefix(rawURL[:comma], "data:"), ";base64")
		if !containsAllowedValue(dataMIMEs, strings.ToLower(mime)) {
			issues = appendIssue(issues, field, "unsupported_format", "data URL 的媒体格式不受 MiniMax-H3 支持")
		}
		if _, err := base64.StdEncoding.DecodeString(rawURL[comma+1:]); err != nil {
			issues = appendIssue(issues, field, "invalid_base64", "data URL 的 Base64 内容无效")
		}
		return issues
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		issues = appendIssue(issues, field, "unsupported_url", "媒体地址必须是无认证信息的公网 HTTP(S) URL")
	}
	return issues
}

// validateListInput 校验 MiniMax-H3 任务列表分页与过滤参数。
func validateListInput(input models.ListVideoTasksInput) []models.ValidationIssue {
	issues := make([]models.ValidationIssue, 0)
	if input.PageNum != nil && *input.PageNum < 1 {
		issues = appendIssue(issues, "page_num", "out_of_range", "page_num 必须从 1 开始")
	}
	if input.PageSize != nil && *input.PageSize < 1 {
		issues = appendIssue(issues, "page_size", "out_of_range", "page_size 必须大于 0")
	}
	if input.Filter == nil {
		return issues
	}
	if input.Filter.Status != nil && !containsAllowedValue([]string{"queued", "running", "succeeded", "failed", "cancelled"}, *input.Filter.Status) {
		issues = appendIssue(issues, "filter.status", "unsupported_value", "status 仅支持 queued、running、succeeded、failed 或 cancelled")
	}
	for index, taskID := range input.Filter.TaskIDs {
		if strings.TrimSpace(taskID) == "" {
			issues = appendIssue(issues, fmt.Sprintf("filter.task_ids[%d]", index), "required", "任务 ID 不能为空")
		}
	}
	if input.Filter.Model != nil && *input.Filter.Model != models.MiniMaxH3ModelID {
		issues = appendIssue(issues, "filter.model", "unsupported_model", "model 仅支持 MiniMax-H3")
	}
	if input.Filter.TaskType != nil && !containsAllowedValue([]string{"generation", "h3_context_ir", "regeneration"}, *input.Filter.TaskType) {
		issues = appendIssue(issues, "filter.task_type", "unsupported_value", "task_type 仅支持 generation、h3_context_ir 或 regeneration")
	}
	return issues
}

// appendIssue 向预检结果追加一个结构化问题。
func appendIssue(issues []models.ValidationIssue, field string, code string, message string) []models.ValidationIssue {
	return append(issues, models.ValidationIssue{Field: field, Code: code, Message: message})
}

// stringValue 安全读取可选字符串。
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// containsString 判断字符串是否位于小型白名单中。
func containsAllowedValue(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
