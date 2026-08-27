package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

const (
	// videoUpscaleOperatorID 是 LAS 视频超分算子的固定标识。
	videoUpscaleOperatorID = "las_video_super_resolution"
	// videoUpscaleOperatorVersion 是 LAS 视频超分算子的固定版本。
	videoUpscaleOperatorVersion = "v1"
	// maxLASResponseBytes 限制异常供应商响应占用的内存。
	maxLASResponseBytes = 1 << 20
)

// UpscaleClient 定义 LAS 视频超分任务的 Submit 和 Poll 能力。
type UpscaleClient interface {
	// Submit 向固定 LAS 算子提交一个已预检的视频超分任务。
	Submit(context.Context, models.VideoUpscaleSubmitInput) (models.CreateVideoUpscaleTaskOutput, error)
	// Poll 查询一个 LAS 视频超分任务的最新状态和结果。
	Poll(context.Context, string) (models.VideoUpscaleTask, error)
}

// lasUpscaleClient 使用标准 HTTP Client 调用 LAS Operator API。
type lasUpscaleClient struct {
	// apiKey 是只用于 LAS Bearer 鉴权的独立密钥。
	apiKey string
	// baseURL 是已移除末尾斜杠的 Operator API 基础地址。
	baseURL string
	// httpClient 统一施加单次 Submit 或 Poll 请求超时。
	httpClient *http.Client
}

// NewUpscaleClient 使用独立 LAS 配置创建视频超分 HTTP Client。
func NewUpscaleClient(cfg config.LASConfig) UpscaleClient {
	return &lasUpscaleClient{
		apiKey:  cfg.APIKey,
		baseURL: strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Submit 将稳定业务输入转换为 LAS Submit 请求并返回任务元信息。
func (c *lasUpscaleClient) Submit(
	ctx context.Context,
	input models.VideoUpscaleSubmitInput,
) (models.CreateVideoUpscaleTaskOutput, error) {
	request := lasSubmitRequest{
		OperatorID:      videoUpscaleOperatorID,
		OperatorVersion: videoUpscaleOperatorVersion,
		Data: lasSubmitData{
			VideoURL:          input.VideoURL,
			OutputTOSPath:     input.OutputTOSPath,
			TargetWidth:       input.TargetWidth,
			TargetHeight:      input.TargetHeight,
			AutoOrientation:   true,
			PreserveAudio:     true,
			OutputBasename:    input.OutputBasename,
			OutputQualityMode: models.VideoUpscaleQualityCompatible,
		},
	}
	var response lasResponse
	if err := c.postJSON(ctx, "/submit", request, &response); err != nil {
		return models.CreateVideoUpscaleTaskOutput{}, err
	}
	if err := validateLASMetadata(response.Metadata, true); err != nil {
		return models.CreateVideoUpscaleTaskOutput{}, err
	}
	return models.CreateVideoUpscaleTaskOutput{
		TaskID:       response.Metadata.TaskID,
		TaskStatus:   response.Metadata.TaskStatus,
		BusinessCode: response.Metadata.BusinessCode,
		ErrorMessage: response.Metadata.ErrorMessage,
	}, nil
}

// Poll 查询 LAS 任务并完整映射元信息与结果地址。
func (c *lasUpscaleClient) Poll(ctx context.Context, taskID string) (models.VideoUpscaleTask, error) {
	request := lasPollRequest{
		OperatorID:      videoUpscaleOperatorID,
		OperatorVersion: videoUpscaleOperatorVersion,
		TaskID:          taskID,
	}
	var response lasResponse
	if err := c.postJSON(ctx, "/poll", request, &response); err != nil {
		return models.VideoUpscaleTask{}, err
	}
	if err := validateLASMetadata(response.Metadata, false); err != nil {
		return models.VideoUpscaleTask{}, err
	}
	return models.VideoUpscaleTask{
		TaskID:            response.Metadata.TaskID,
		TaskStatus:        response.Metadata.TaskStatus,
		SubmitTime:        response.Metadata.SubmitTime,
		EndTime:           response.Metadata.EndTime,
		BusinessCode:      response.Metadata.BusinessCode,
		ErrorMessage:      response.Metadata.ErrorMessage,
		OutputVideoTOSURL: response.Data.OutputVideoTOSURL,
		OutputVideoURL:    response.Data.OutputVideoURL,
		Processed:         response.Data.Processed,
	}, nil
}

// postJSON 发送不自动重试的 JSON POST 请求并限制响应体大小。
func (c *lasUpscaleClient) postJSON(
	ctx context.Context,
	path string,
	requestBody any,
	responseBody any,
) error {
	payload, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	data, err := io.ReadAll(io.LimitReader(response.Body, maxLASResponseBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxLASResponseBytes {
		return errors.New("LAS 响应体超过 1 MiB 上限")
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		message := strings.TrimSpace(string(data))
		return errors.New("LAS HTTP " + strconv.Itoa(response.StatusCode) + ": " + message)
	}
	if err = json.Unmarshal(data, responseBody); err != nil {
		return err
	}
	return nil
}

// validateLASMetadata 校验 HTTP 成功响应中的 LAS 业务码和任务标识。
func validateLASMetadata(metadata lasMetadata, requirePendingSuccess bool) error {
	if metadata.BusinessCode != "0" {
		if strings.TrimSpace(metadata.ErrorMessage) != "" {
			return errors.New(metadata.ErrorMessage)
		}
		return errors.New("LAS 业务错误: " + metadata.BusinessCode)
	}
	if strings.TrimSpace(metadata.TaskID) == "" {
		return errors.New("LAS 响应缺少 task_id")
	}
	if requirePendingSuccess && strings.TrimSpace(metadata.TaskStatus) == "" {
		return errors.New("LAS Submit 响应缺少 task_status")
	}
	return nil
}

// lasSubmitRequest 是 LAS Submit 接口的固定请求结构。
type lasSubmitRequest struct {
	OperatorID      string        `json:"operator_id"`
	OperatorVersion string        `json:"operator_version"`
	Data            lasSubmitData `json:"data"`
}

// lasSubmitData 是 LAS 视频超分算子的受控输入参数。
type lasSubmitData struct {
	VideoURL          string `json:"video_url"`
	OutputTOSPath     string `json:"output_tos_path"`
	TargetWidth       int    `json:"target_width"`
	TargetHeight      int    `json:"target_height"`
	AutoOrientation   bool   `json:"auto_orientation"`
	PreserveAudio     bool   `json:"preserve_audio"`
	OutputBasename    string `json:"output_basename"`
	OutputQualityMode string `json:"output_quality_mode"`
}

// lasPollRequest 是 LAS Poll 接口的固定请求结构。
type lasPollRequest struct {
	OperatorID      string `json:"operator_id"`
	OperatorVersion string `json:"operator_version"`
	TaskID          string `json:"task_id"`
}

// lasResponse 是 Submit 和 Poll 共用的 LAS 响应信封。
type lasResponse struct {
	Metadata lasMetadata `json:"metadata"`
	Data     lasData     `json:"data"`
}

// lasMetadata 保存 LAS 任务状态和业务错误字段。
type lasMetadata struct {
	TaskID       string `json:"task_id"`
	TaskStatus   string `json:"task_status"`
	SubmitTime   string `json:"submit_time"`
	EndTime      string `json:"end_time"`
	BusinessCode string `json:"business_code"`
	ErrorMessage string `json:"error_msg"`
}

// lasData 保存 LAS 视频超分结果地址和实际处理标识。
type lasData struct {
	OutputVideoTOSURL string `json:"output_video_tos_url"`
	OutputVideoURL    string `json:"output_video_url"`
	Processed         *bool  `json:"processed"`
}
