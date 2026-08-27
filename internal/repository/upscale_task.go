package repository

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"xorm.io/xorm"

	"mcp-minimax-h3/internal/models"
)

// UpscaleTaskRepository 定义 LAS 视频超分任务记录的持久化能力。
type UpscaleTaskRepository interface {
	// Create 保存 LAS 成功创建的任务和已解析的提交参数。
	Create(context.Context, models.VideoUpscaleSubmitInput, models.CreateVideoUpscaleTaskOutput) error
	// UpdateTask 使用最新 LAS Poll 快照刷新已记录任务。
	UpdateTask(context.Context, models.VideoUpscaleTask) error
}

// XORMUpscaleTaskRepository 使用 PostgreSQL 保存 LAS 视频超分任务记录。
type XORMUpscaleTaskRepository struct {
	// engine 是已通过启动检查的 XORM PostgreSQL 引擎。
	engine *xorm.Engine
	// storeRequestPayload 控制是否保存完整 LAS Submit 参数 JSON。
	storeRequestPayload bool
	// log 记录序列化和数据库错误。
	log *slog.Logger
}

// NewXORMUpscaleTaskRepository 创建 LAS 视频超分任务仓储。
func NewXORMUpscaleTaskRepository(
	engine *xorm.Engine,
	storeRequestPayload bool,
	logger *slog.Logger,
) *XORMUpscaleTaskRepository {
	if engine == nil {
		panic("repository: XORM Engine 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &XORMUpscaleTaskRepository{
		engine:              engine,
		storeRequestPayload: storeRequestPayload,
		log:                 logger,
	}
}

// Create 保存已由 LAS 成功创建的任务，不会再次请求供应商接口。
func (r *XORMUpscaleTaskRepository) Create(
	ctx context.Context,
	input models.VideoUpscaleSubmitInput,
	output models.CreateVideoUpscaleTaskOutput,
) error {
	requestPayload := ""
	if r.storeRequestPayload {
		data, err := json.Marshal(input)
		if err != nil {
			r.log.Error(err.Error())
			return err
		}
		requestPayload = string(data)
	}
	responsePayload, err := json.Marshal(output)
	if err != nil {
		r.log.Error(err.Error())
		return err
	}
	status := output.TaskStatus
	if status == "" {
		status = "PENDING"
	}
	record := &models.VideoUpscaleTaskRecord{
		TaskID:          output.TaskID,
		Status:          status,
		VideoURL:        input.VideoURL,
		Resolution:      input.Resolution,
		TargetWidth:     input.TargetWidth,
		TargetHeight:    input.TargetHeight,
		OutputTOSPath:   input.OutputTOSPath,
		OutputBasename:  input.OutputBasename,
		BusinessCode:    output.BusinessCode,
		ErrorMessage:    output.ErrorMessage,
		RequestPayload:  requestPayload,
		ResponsePayload: string(responsePayload),
	}
	if _, err = r.engine.Context(ctx).Insert(record); err != nil {
		r.log.Error(err.Error())
		return err
	}
	return nil
}

// UpdateTask 使用最新 LAS 快照刷新任务状态和输出地址。
func (r *XORMUpscaleTaskRepository) UpdateTask(
	ctx context.Context,
	task models.VideoUpscaleTask,
) error {
	responsePayload, err := json.Marshal(task)
	if err != nil {
		r.log.Error(err.Error())
		return err
	}
	now := time.Now().UTC()
	record := &models.VideoUpscaleTaskRecord{
		Status:             task.TaskStatus,
		BusinessCode:       task.BusinessCode,
		ErrorMessage:       task.ErrorMessage,
		ResponsePayload:    string(responsePayload),
		OutputVideoTOSURL:  task.OutputVideoTOSURL,
		OutputVideoURL:     task.OutputVideoURL,
		Processed:          task.Processed,
		ProviderSubmitTime: task.SubmitTime,
		ProviderEndTime:    task.EndTime,
		LastSyncedAt:       &now,
	}
	columns := []string{
		"status",
		"business_code",
		"error_message",
		"response_payload",
		"provider_submit_time",
		"provider_end_time",
		"last_synced_at",
		"updated_at",
	}
	if task.OutputVideoTOSURL != "" {
		columns = append(columns, "output_video_tos_url")
	}
	if task.OutputVideoURL != "" {
		columns = append(columns, "output_video_url")
	}
	if task.Processed != nil {
		columns = append(columns, "processed")
	}
	if _, err = r.engine.Context(ctx).
		Where("task_id = ?", task.TaskID).
		Cols(columns...).
		Update(record); err != nil {
		r.log.Error(err.Error())
		return err
	}
	return nil
}
