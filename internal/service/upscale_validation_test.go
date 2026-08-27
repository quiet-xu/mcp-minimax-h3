package service

import (
	"testing"

	"mcp-minimax-h3/internal/models"
)

// TestValidateVideoUpscaleInputAcceptsSupportedURLs 验证公网地址和 TOS 对象地址可用于提交超分。
func TestValidateVideoUpscaleInputAcceptsSupportedURLs(t *testing.T) {
	videoURLs := []string{
		"http://example.com/video.mp4",
		"https://example.com/video.mp4",
		"tos://input-bucket/path/video.mp4",
	}
	for _, videoURL := range videoURLs {
		t.Run(videoURL, func(t *testing.T) {
			output := validateVideoUpscaleInput(models.VideoUpscaleTaskInput{
				VideoURL:   videoURL,
				Resolution: "1080p",
			}, "tos://output-bucket/upscale/")
			if !output.Valid || len(output.Issues) != 0 {
				t.Fatalf("validation output = %#v", output)
			}
		})
	}
}

// TestValidateVideoUpscaleInputMapsResolution 验证清晰度档位映射为 LAS 使用的固定宽高。
func TestValidateVideoUpscaleInputMapsResolution(t *testing.T) {
	testCases := []struct {
		resolution string
		width      int
		height     int
	}{
		{resolution: "1080p", width: 1920, height: 1080},
		{resolution: "4k", width: 3840, height: 2160},
	}
	for _, testCase := range testCases {
		t.Run(testCase.resolution, func(t *testing.T) {
			output := validateVideoUpscaleInput(models.VideoUpscaleTaskInput{
				VideoURL:   "https://example.com/video.mp4",
				Resolution: testCase.resolution,
			}, "tos://output-bucket/upscale/")
			if !output.Valid || output.TargetWidth != testCase.width || output.TargetHeight != testCase.height {
				t.Fatalf("validation output = %#v", output)
			}
			if !output.PreserveAudio || output.QualityMode != "compatible" {
				t.Fatalf("fixed output options = %#v", output)
			}
		})
	}
}

// TestValidateVideoUpscaleInputRejectsMalformedValues 验证非法地址、分辨率和输出目录全部被结构化拒绝。
func TestValidateVideoUpscaleInputRejectsMalformedValues(t *testing.T) {
	testCases := []struct {
		name       string
		input      models.VideoUpscaleTaskInput
		outputPath string
		field      string
	}{
		{
			name:       "empty_url",
			input:      models.VideoUpscaleTaskInput{Resolution: "1080p"},
			outputPath: "tos://output-bucket/upscale/",
			field:      "video_url",
		},
		{
			name:       "unsupported_scheme",
			input:      models.VideoUpscaleTaskInput{VideoURL: "file:///tmp/video.mp4", Resolution: "1080p"},
			outputPath: "tos://output-bucket/upscale/",
			field:      "video_url",
		},
		{
			name:       "missing_http_host",
			input:      models.VideoUpscaleTaskInput{VideoURL: "https:///video.mp4", Resolution: "1080p"},
			outputPath: "tos://output-bucket/upscale/",
			field:      "video_url",
		},
		{
			name:       "missing_tos_key",
			input:      models.VideoUpscaleTaskInput{VideoURL: "tos://input-bucket", Resolution: "1080p"},
			outputPath: "tos://output-bucket/upscale/",
			field:      "video_url",
		},
		{
			name:       "unsupported_resolution",
			input:      models.VideoUpscaleTaskInput{VideoURL: "https://example.com/video.mp4", Resolution: "720p"},
			outputPath: "tos://output-bucket/upscale/",
			field:      "resolution",
		},
		{
			name:       "invalid_output_path",
			input:      models.VideoUpscaleTaskInput{VideoURL: "https://example.com/video.mp4", Resolution: "1080p"},
			outputPath: "https://example.com/output/",
			field:      "output_tos_path",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			output := validateVideoUpscaleInput(testCase.input, testCase.outputPath)
			if output.Valid {
				t.Fatalf("validation output = %#v, want invalid", output)
			}
			if !hasValidationIssue(output.Issues, testCase.field) {
				t.Fatalf("issues = %#v, want field %q", output.Issues, testCase.field)
			}
		})
	}
}

// TestValidateVideoUpscaleInputReturnsAllIssues 验证调用方一次即可收到全部可修正问题。
func TestValidateVideoUpscaleInputReturnsAllIssues(t *testing.T) {
	output := validateVideoUpscaleInput(
		models.VideoUpscaleTaskInput{VideoURL: "file:///tmp/video.mp4", Resolution: "720p"},
		"invalid-output",
	)
	if output.Valid || len(output.Issues) != 3 {
		t.Fatalf("validation output = %#v, want three issues", output)
	}
}

// hasValidationIssue 判断预检问题中是否包含指定字段。
func hasValidationIssue(issues []models.ValidationIssue, field string) bool {
	for _, issue := range issues {
		if issue.Field == field {
			return true
		}
	}
	return false
}
