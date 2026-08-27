package service

import (
	"encoding/base64"
	"strings"
	"testing"

	"mcp-minimax-h3/internal/models"
)

// TestValidateCreateInputAcceptsMiniMaxH3Scenes 验证三类官方生成场景可通过预检。
func TestValidateCreateInputAcceptsMiniMaxH3Scenes(t *testing.T) {
	tests := []models.CreateVideoTaskInput{
		createInput([]models.ContentItem{textItem("城市夜景")}, "16:9"),
		createInput([]models.ContentItem{textItem("让画面动起来"), imageItem("https://example.com/first.png", "first_frame")}, "adaptive"),
		createInput([]models.ContentItem{
			textItem("参考这些素材生成视频"),
			imageItem("data:image/png;base64,"+base64.StdEncoding.EncodeToString([]byte("image")), "reference_image"),
			videoItem("https://example.com/reference.mp4"),
			audioItem("https://example.com/reference.mp3"),
		}, "adaptive"),
	}
	for index, input := range tests {
		if output := validateCreateInput(input); !output.Valid {
			t.Fatalf("case %d issues = %#v", index, output.Issues)
		}
	}
}

// TestValidateCreateInputRejectsMiniMaxH3Violations 验证模型、必填项、场景混用和媒体协议错误。
func TestValidateCreateInputRejectsMiniMaxH3Violations(t *testing.T) {
	input := createInput([]models.ContentItem{
		imageItem("https://example.com/first.png", "first_frame"),
		videoItem("data:video/mp4;base64,AAAA"),
		audioItem("https://example.com/reference.mp3"),
	}, "adaptive")
	input.Model = "MiniMax-H2"
	input.Resolution = "1080p"
	input.Duration = 16
	output := validateCreateInput(input)
	for _, code := range []string{"unsupported_model", "unsupported_value", "out_of_range", "unsupported_url", "mixed_generation_scenes", "invalid_text_count"} {
		if !hasIssueCode(output.Issues, code) {
			t.Fatalf("issues = %#v, want %q", output.Issues, code)
		}
	}
}

// TestValidateCreateInputRequiresConcreteTextRatio 验证文生视频必须指定非 adaptive 比例。
func TestValidateCreateInputRequiresConcreteTextRatio(t *testing.T) {
	input := createInput([]models.ContentItem{textItem("城市夜景")}, "adaptive")
	if output := validateCreateInput(input); output.Valid || !hasIssueCode(output.Issues, "required") {
		t.Fatalf("output = %#v", output)
	}
}

// TestValidateListInput 验证 MiniMax-H3 列表分页和过滤条件。
func TestValidateListInput(t *testing.T) {
	pageNum := 0
	pageSize := 0
	status := "expired"
	model := "MiniMax-H2"
	taskType := "unknown"
	issues := validateListInput(models.ListVideoTasksInput{
		PageNum: &pageNum, PageSize: &pageSize,
		Filter: &models.VideoTaskFilter{Status: &status, Model: &model, TaskType: &taskType, TaskIDs: []string{""}},
	})
	for _, code := range []string{"out_of_range", "unsupported_value", "unsupported_model", "required"} {
		if !hasIssueCode(issues, code) {
			t.Fatalf("issues = %#v, want %q", issues, code)
		}
	}
}

// createInput 创建预检测试使用的基础 MiniMax-H3 请求。
func createInput(content []models.ContentItem, ratio string) models.CreateVideoTaskInput {
	return models.CreateVideoTaskInput{Model: models.MiniMaxH3ModelID, Content: content, Resolution: "2K", Duration: 5, Ratio: &ratio}
}

// textItem 创建测试用文本输入。
func textItem(text string) models.ContentItem {
	return models.ContentItem{Type: "text", Text: &text}
}

// imageItem 创建测试用图片输入。
func imageItem(rawURL string, role string) models.ContentItem {
	item := models.ContentItem{Type: "image_url", ImageURL: &models.ImageURL{URL: rawURL}}
	if role != "" {
		item.Role = &role
	}
	return item
}

// videoItem 创建测试用参考视频输入。
func videoItem(rawURL string) models.ContentItem {
	role := "reference_video"
	return models.ContentItem{Type: "video_url", VideoURL: &models.VideoURL{URL: rawURL}, Role: &role}
}

// audioItem 创建测试用参考音频输入。
func audioItem(rawURL string) models.ContentItem {
	role := "reference_audio"
	return models.ContentItem{Type: "audio_url", AudioURL: &models.AudioURL{URL: rawURL}, Role: &role}
}

// hasIssueCode 判断预检问题集合是否包含指定代码。
func hasIssueCode(issues []models.ValidationIssue, code string) bool {
	for _, issue := range issues {
		if strings.EqualFold(issue.Code, code) {
			return true
		}
	}
	return false
}
