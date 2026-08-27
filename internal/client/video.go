// Package client 使用 MiniMax 开放平台 HTTP API 访问 H3 视频任务接口。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

const maxMiniMaxResponseBytes = 4 << 20

// VideoClient 定义 MiniMax-H3 视频任务的远程访问能力。
type VideoClient interface {
	// CreateTask 创建可能产生费用的视频生成任务。
	CreateTask(context.Context, models.CreateVideoTaskInput) (models.CreateVideoTaskOutput, error)
	// GetTask 查询最近七天内的单个 H3 任务。
	GetTask(context.Context, string) (models.VideoTask, error)
	// ListTasks 分页查询最近七天内的 H3 任务。
	ListTasks(context.Context, models.ListVideoTasksInput) (models.ListVideoTasksOutput, error)
	// DeleteTask 取消 queued 任务或删除 succeeded、failed 任务记录。
	DeleteTask(context.Context, string) (models.DeleteVideoTaskOutput, error)
}

// miniMaxVideoClient 将稳定业务协议映射到 MiniMax V2 HTTP API。
type miniMaxVideoClient struct {
	// baseURL 是不含具体接口路径的 MiniMax API 根地址。
	baseURL string
	// apiKey 是写入 Authorization Bearer 头的接口密钥。
	apiKey string
	// httpClient 为单次请求提供总超时且不执行业务层重试。
	httpClient *http.Client
}

// miniMaxTaskEnvelope 是单任务查询响应的外层结构。
type miniMaxTaskEnvelope struct {
	// Task 是查询到的 H3 共享任务快照。
	Task models.VideoTask `json:"task"`
}

// miniMaxAPIError 是 MiniMax 统一错误响应。
type miniMaxAPIError struct {
	// Type 是错误响应的固定类型标识。
	Type string `json:"type"`
	// Error 保存具体错误类型、消息和 HTTP 状态文本。
	Error struct {
		// Type 是 MiniMax 错误分类。
		Type string `json:"type"`
		// Message 是可安全返回给调用方的错误消息。
		Message string `json:"message"`
		// HTTPCode 是响应体中的 HTTP 状态码文本。
		HTTPCode string `json:"http_code"`
	} `json:"error"`
	// RequestID 是供应商请求追踪标识。
	RequestID string `json:"request_id"`
}

// NewVideoClient 创建不自动重试计费请求的 MiniMax-H3 HTTP Client。
func NewVideoClient(cfg config.MiniMaxConfig) VideoClient {
	return &miniMaxVideoClient{
		baseURL: strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		apiKey:  strings.TrimSpace(cfg.APIKey),
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

// newVideoClientWithHTTP 创建测试可注入 HTTP 传输层的视频 Client。
func newVideoClientWithHTTP(baseURL string, apiKey string, httpClient *http.Client) VideoClient {
	return &miniMaxVideoClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: httpClient,
	}
}

// CreateTask 调用 POST /v2/video_generation 创建视频任务。
func (c *miniMaxVideoClient) CreateTask(
	ctx context.Context,
	input models.CreateVideoTaskInput,
) (models.CreateVideoTaskOutput, error) {
	var output models.CreateVideoTaskOutput
	err := c.doJSON(ctx, http.MethodPost, "/v2/video_generation", nil, input, &output)
	if err != nil {
		return models.CreateVideoTaskOutput{}, err
	}
	return output, nil
}

// GetTask 调用 GET /v2/query/video_generation/{task_id} 查询任务。
func (c *miniMaxVideoClient) GetTask(ctx context.Context, taskID string) (models.VideoTask, error) {
	var output miniMaxTaskEnvelope
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/v2/query/video_generation/"+url.PathEscape(taskID),
		nil,
		nil,
		&output,
	)
	if err != nil {
		return models.VideoTask{}, err
	}
	return output.Task, nil
}

// ListTasks 调用 GET /v2/query/video_generation 分页查询任务。
func (c *miniMaxVideoClient) ListTasks(
	ctx context.Context,
	input models.ListVideoTasksInput,
) (models.ListVideoTasksOutput, error) {
	query := make(url.Values)
	if input.PageNum != nil {
		query.Set("page_num", strconv.Itoa(*input.PageNum))
	}
	if input.PageSize != nil {
		query.Set("page_size", strconv.Itoa(*input.PageSize))
	}
	if input.Filter != nil {
		if input.Filter.Status != nil {
			query.Set("filter.status", *input.Filter.Status)
		}
		for _, taskID := range input.Filter.TaskIDs {
			query.Add("filter.task_ids", taskID)
		}
		if input.Filter.Model != nil {
			query.Set("filter.model", *input.Filter.Model)
		}
		if input.Filter.TaskType != nil {
			query.Set("filter.task_type", *input.Filter.TaskType)
		}
	}
	var output models.ListVideoTasksOutput
	err := c.doJSON(ctx, http.MethodGet, "/v2/query/video_generation", query, nil, &output)
	if err != nil {
		return models.ListVideoTasksOutput{}, err
	}
	if output.Items == nil {
		output.Items = []models.VideoTask{}
	}
	return output, nil
}

// DeleteTask 调用 DELETE /v2/video_generation/{task_id} 执行状态相关操作。
func (c *miniMaxVideoClient) DeleteTask(
	ctx context.Context,
	taskID string,
) (models.DeleteVideoTaskOutput, error) {
	var output models.DeleteVideoTaskOutput
	err := c.doJSON(
		ctx,
		http.MethodDelete,
		"/v2/video_generation/"+url.PathEscape(taskID),
		nil,
		nil,
		&output,
	)
	if err != nil {
		return models.DeleteVideoTaskOutput{}, err
	}
	return output, nil
}

// doJSON 发送一次带 Bearer 鉴权的 JSON 请求并限制响应体大小。
func (c *miniMaxVideoClient) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	input any,
	output any,
) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	requestURL := c.baseURL + path
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxMiniMaxResponseBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxMiniMaxResponseBytes {
		return errors.New("MiniMax 响应体超过 4 MiB 安全上限")
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return decodeMiniMaxError(response.StatusCode, data)
	}
	if output == nil || len(data) == 0 {
		return nil
	}
	if err = json.Unmarshal(data, output); err != nil {
		return err
	}
	return nil
}

// decodeMiniMaxError 将官方错误响应转换为保留状态码和 request_id 的安全错误。
func decodeMiniMaxError(statusCode int, data []byte) error {
	var response miniMaxAPIError
	if err := json.Unmarshal(data, &response); err != nil {
		return errors.New("MiniMax API 返回 HTTP " + strconv.Itoa(statusCode))
	}
	message := strings.TrimSpace(response.Error.Message)
	if message == "" {
		message = http.StatusText(statusCode)
	}
	if response.RequestID == "" {
		return fmt.Errorf("MiniMax API HTTP %d: %s", statusCode, message)
	}
	return fmt.Errorf("MiniMax API HTTP %d: %s (request_id=%s)", statusCode, message, response.RequestID)
}
