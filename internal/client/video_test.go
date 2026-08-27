package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// TestMiniMaxVideoClientTaskLifecycle 验证创建、查询、列表和删除请求映射到 V2 API。
func TestMiniMaxVideoClientTaskLifecycle(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization = %q", request.Header.Get("Authorization"))
		}
		response.Header().Set("Content-Type", "application/json")
		switch {
		case request.Method == http.MethodPost && request.URL.Path == "/v2/video_generation":
			var input models.CreateVideoTaskInput
			if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
				t.Errorf("Decode() error = %v", err)
			}
			if input.Model != models.MiniMaxH3ModelID || input.Resolution != "2K" || input.Duration != 5 {
				t.Errorf("create input = %#v", input)
			}
			_, _ = response.Write([]byte(`{"task_id":"task-created"}`))
		case request.Method == http.MethodGet && request.URL.Path == "/v2/query/video_generation/task-created":
			_, _ = response.Write([]byte(`{"task":{"id":"task-created","model":"MiniMax-H3","status":"succeeded","content":{"url":"https://example.com/result.mp4"},"resolution":"2K","duration":5,"usage":{"total_seconds":5,"total_tokens":30},"ratio":"16:9","task_type":"generation","modality":"video"}}`))
		case request.Method == http.MethodGet && request.URL.Path == "/v2/query/video_generation":
			if request.URL.Query().Get("page_num") != "2" ||
				request.URL.Query().Get("filter.status") != "running" ||
				len(request.URL.Query()["filter.task_ids"]) != 2 ||
				request.URL.Query().Get("filter.task_type") != "generation" {
				t.Errorf("list query = %v", request.URL.Query())
			}
			_, _ = response.Write([]byte(`{"items":[{"id":"task-listed","model":"MiniMax-H3","status":"running"}],"total":1}`))
		case request.Method == http.MethodDelete && request.URL.Path == "/v2/video_generation/task-created":
			_, _ = response.Write([]byte(`{"task_id":"task-created","action":"deleted","status":"deleted"}`))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	videoClient := newVideoClientWithHTTP(server.URL, "test-key", server.Client())
	output, err := videoClient.CreateTask(context.Background(), validCreateInput())
	if err != nil || output.ID != "task-created" {
		t.Fatalf("CreateTask() output = %#v, error = %v", output, err)
	}
	task, err := videoClient.GetTask(context.Background(), output.ID)
	if err != nil || task.Content.URL == "" || task.Usage.TotalTokens != 30 {
		t.Fatalf("GetTask() task = %#v, error = %v", task, err)
	}
	pageNum := 2
	pageSize := 20
	status := "running"
	taskType := "generation"
	list, err := videoClient.ListTasks(context.Background(), models.ListVideoTasksInput{
		PageNum: &pageNum, PageSize: &pageSize,
		Filter: &models.VideoTaskFilter{Status: &status, TaskIDs: []string{"a", "b"}, TaskType: &taskType},
	})
	if err != nil || list.Total != 1 || list.Items[0].ID != "task-listed" {
		t.Fatalf("ListTasks() output = %#v, error = %v", list, err)
	}
	deleted, err := videoClient.DeleteTask(context.Background(), output.ID)
	if err != nil || deleted.Action != "deleted" || deleted.Status != "deleted" {
		t.Fatalf("DeleteTask() output = %#v, error = %v", deleted, err)
	}
	if calls.Load() != 4 {
		t.Fatalf("calls = %d, want 4", calls.Load())
	}
}

// TestMiniMaxVideoClientDoesNotRetryCreate 验证计费创建请求失败时不会自动重试。
func TestMiniMaxVideoClientDoesNotRetryCreate(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		response.WriteHeader(http.StatusInternalServerError)
		_, _ = response.Write([]byte(`{"type":"error","error":{"message":"internal error"},"request_id":"request-1"}`))
	}))
	defer server.Close()
	videoClient := NewVideoClient(config.MiniMaxConfig{APIKey: "test-key", BaseURL: server.URL, TimeoutSeconds: 5})
	_, err := videoClient.CreateTask(context.Background(), validCreateInput())
	if err == nil || !strings.Contains(err.Error(), "request-1") {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

// validCreateInput 返回 HTTP Client 测试使用的合法文生视频请求。
func validCreateInput() models.CreateVideoTaskInput {
	prompt := "生成一段视频"
	ratio := "16:9"
	return models.CreateVideoTaskInput{
		Model: models.MiniMaxH3ModelID, Content: []models.ContentItem{{Type: "text", Text: &prompt}},
		Resolution: "2K", Duration: 5, Ratio: &ratio,
	}
}
