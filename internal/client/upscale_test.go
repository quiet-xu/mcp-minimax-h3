package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// TestLASUpscaleClientSubmit 验证 Submit 请求固定使用受控算子、输出选项和 Bearer 鉴权。
func TestLASUpscaleClientSubmit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/submit" {
			t.Fatalf("request = %s %s", request.Method, request.URL.Path)
		}
		if request.Header.Get("Authorization") != "Bearer las-secret" {
			t.Fatalf("Authorization = %q", request.Header.Get("Authorization"))
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("Content-Type = %q", request.Header.Get("Content-Type"))
		}
		var body struct {
			OperatorID      string `json:"operator_id"`
			OperatorVersion string `json:"operator_version"`
			Data            struct {
				VideoURL          string `json:"video_url"`
				OutputTOSPath     string `json:"output_tos_path"`
				TargetWidth       int    `json:"target_width"`
				TargetHeight      int    `json:"target_height"`
				AutoOrientation   bool   `json:"auto_orientation"`
				PreserveAudio     bool   `json:"preserve_audio"`
				OutputBasename    string `json:"output_basename"`
				OutputQualityMode string `json:"output_quality_mode"`
			} `json:"data"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if body.OperatorID != "las_video_super_resolution" || body.OperatorVersion != "v1" {
			t.Fatalf("operator = %q %q", body.OperatorID, body.OperatorVersion)
		}
		if body.Data.VideoURL != "https://example.com/input.mp4" ||
			body.Data.OutputTOSPath != "tos://bucket/results/" ||
			body.Data.TargetWidth != 3840 ||
			body.Data.TargetHeight != 2160 ||
			!body.Data.AutoOrientation ||
			!body.Data.PreserveAudio ||
			body.Data.OutputBasename != "upscale-123" ||
			body.Data.OutputQualityMode != "compatible" {
			t.Fatalf("submit data = %#v", body.Data)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"metadata":{"task_id":"task-123","task_status":"PENDING","business_code":"0","error_msg":""}}`))
	}))
	defer server.Close()

	upscaleClient := NewUpscaleClient(config.LASConfig{
		Enabled:        true,
		APIKey:         "las-secret",
		BaseURL:        server.URL,
		OutputTOSPath:  "tos://bucket/results/",
		TimeoutSeconds: 5,
	})
	output, err := upscaleClient.Submit(context.Background(), models.VideoUpscaleSubmitInput{
		VideoUpscaleTaskInput: models.VideoUpscaleTaskInput{
			VideoURL:   "https://example.com/input.mp4",
			Resolution: "4k",
		},
		TargetWidth:    3840,
		TargetHeight:   2160,
		OutputTOSPath:  "tos://bucket/results/",
		OutputBasename: "upscale-123",
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	if output.TaskID != "task-123" || output.TaskStatus != "PENDING" || output.BusinessCode != "0" {
		t.Fatalf("Submit() output = %#v", output)
	}
}

// TestLASUpscaleClientPoll 验证 Poll 请求和完成结果字段完整映射。
func TestLASUpscaleClientPoll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/poll" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		var body map[string]string
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if body["operator_id"] != "las_video_super_resolution" ||
			body["operator_version"] != "v1" ||
			body["task_id"] != "task-123" {
			t.Fatalf("poll body = %#v", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{
			"metadata":{
				"task_id":"task-123",
				"task_status":"COMPLETED",
				"submit_time":"2026-08-16T10:00:00+08:00",
				"end_time":"2026-08-16T10:03:00+08:00",
				"business_code":"0",
				"error_msg":""
			},
			"data":{
				"output_video_tos_url":"tos://bucket/results/output.mp4",
				"output_video_url":"https://example.com/output.mp4",
				"processed":true
			}
		}`))
	}))
	defer server.Close()

	upscaleClient := NewUpscaleClient(testLASConfig(server.URL))
	task, err := upscaleClient.Poll(context.Background(), "task-123")
	if err != nil {
		t.Fatalf("Poll() error = %v", err)
	}
	if task.TaskStatus != "COMPLETED" ||
		task.OutputVideoTOSURL != "tos://bucket/results/output.mp4" ||
		task.OutputVideoURL != "https://example.com/output.mp4" ||
		task.Processed == nil || !*task.Processed {
		t.Fatalf("Poll() task = %#v", task)
	}
}

// TestLASUpscaleClientRejectsInvalidResponses 验证供应商 HTTP、业务码和响应结构异常不会被当作成功。
func TestLASUpscaleClientRejectsInvalidResponses(t *testing.T) {
	testCases := []struct {
		name       string
		statusCode int
		body       string
		want       string
	}{
		{name: "http_error", statusCode: http.StatusUnauthorized, body: `{"error":"unauthorized"}`, want: "401"},
		{name: "invalid_json", statusCode: http.StatusOK, body: `{`, want: "unexpected"},
		{name: "business_error", statusCode: http.StatusOK, body: `{"metadata":{"task_id":"task-1","task_status":"FAILED","business_code":"Video.Invalid","error_msg":"bad video"}}`, want: "bad video"},
		{name: "missing_task_id", statusCode: http.StatusOK, body: `{"metadata":{"task_status":"PENDING","business_code":"0"}}`, want: "task_id"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(testCase.statusCode)
				_, _ = writer.Write([]byte(testCase.body))
			}))
			defer server.Close()

			upscaleClient := NewUpscaleClient(testLASConfig(server.URL))
			_, err := upscaleClient.Submit(context.Background(), models.VideoUpscaleSubmitInput{
				VideoUpscaleTaskInput: models.VideoUpscaleTaskInput{VideoURL: "https://example.com/input.mp4", Resolution: "1080p"},
				TargetWidth:           1920,
				TargetHeight:          1080,
				OutputTOSPath:         "tos://bucket/results/",
				OutputBasename:        "upscale-error",
			})
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(testCase.want)) {
				t.Fatalf("Submit() error = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

// testLASConfig 返回指向测试服务的有效 LAS Client 配置。
func testLASConfig(baseURL string) config.LASConfig {
	return config.LASConfig{
		Enabled:        true,
		APIKey:         "las-secret",
		BaseURL:        baseURL,
		OutputTOSPath:  "tos://bucket/results/",
		TimeoutSeconds: 5,
	}
}
