// Package repository 使用 XORM 持久化 MiniMax-H3 视频任务记录。
package repository

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"xorm.io/xorm"

	"mcp-minimax-h3/internal/models"
)

// TaskRepository 定义视频任务记录的持久化能力。
type TaskRepository interface {
	// Create 保存 MiniMax 成功创建的任务和原始创建参数。
	Create(context.Context, models.CreateVideoTaskInput, models.CreateVideoTaskOutput) error
	// UpdateTask 使用最新 MiniMax 快照刷新一个已记录任务。
	UpdateTask(context.Context, models.VideoTask) error
	// UpdateTasks 使用最新 MiniMax 快照刷新多个已记录任务。
	UpdateTasks(context.Context, []models.VideoTask) error
	// MarkHandled 标记 MiniMax 取消或删除接口已经成功处理的任务。
	MarkHandled(context.Context, string, string) error
	// GetArchive 读取任务最近一次 TOS 归档状态。
	GetArchive(context.Context, string) (models.VideoArchive, bool, error)
	// UpdateArchive 保存任务最近一次 TOS 归档结果并返回是否命中已有记录。
	UpdateArchive(context.Context, string, models.VideoArchive) (bool, error)
}

// XORMTaskRepository 使用 PostgreSQL 保存任务记录。
type XORMTaskRepository struct {
	// engine 是已通过启动检查的 XORM PostgreSQL 引擎。
	engine *xorm.Engine
	// storeRequestPayload 控制是否保存可能包含敏感内容或大体积 Base64 的完整请求。
	storeRequestPayload bool
	// log 记录序列化和数据库错误。
	log *slog.Logger
}

// NewXORMTaskRepository 创建 PostgreSQL 任务仓储。
func NewXORMTaskRepository(
	engine *xorm.Engine,
	storeRequestPayload bool,
	logger *slog.Logger,
) *XORMTaskRepository {
	if engine == nil {
		panic("repository: XORM Engine 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &XORMTaskRepository{
		engine:              engine,
		storeRequestPayload: storeRequestPayload,
		log:                 logger,
	}
}

// Create 保存已由 MiniMax 成功创建的任务；不会再次调用供应商接口。
func (r *XORMTaskRepository) Create(
	ctx context.Context,
	input models.CreateVideoTaskInput,
	output models.CreateVideoTaskOutput,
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
	record := &models.VideoTaskRecord{
		TaskID:         output.ID,
		Model:          input.Model,
		Status:         "submitted",
		AIGCWatermark:  input.AIGCWatermark,
		Resolution:     input.Resolution,
		Ratio:          stringValue(input.Ratio),
		Duration:       input.Duration,
		TaskType:       "generation",
		Modality:       "video",
		RequestPayload: requestPayload,
	}
	if _, err := r.engine.Context(ctx).Insert(record); err != nil {
		r.log.Error(err.Error())
		return err
	}
	return nil
}

// UpdateTask 使用最新官方快照刷新任务记录；未由本服务创建的任务不会被插入。
func (r *XORMTaskRepository) UpdateTask(ctx context.Context, task models.VideoTask) error {
	return r.updateTask(ctx, task)
}

// UpdateTasks 逐条刷新当前列表中已由本服务记录的任务。
func (r *XORMTaskRepository) UpdateTasks(ctx context.Context, tasks []models.VideoTask) error {
	var firstError error
	for _, task := range tasks {
		if err := r.updateTask(ctx, task); err != nil {
			r.log.Error(err.Error())
			if firstError == nil {
				firstError = err
			}
		}
	}
	return firstError
}

// MarkHandled 将 MiniMax 取消或删除结果写入已有任务记录。
func (r *XORMTaskRepository) MarkHandled(ctx context.Context, taskID string, status string) error {
	record := &models.VideoTaskRecord{
		Status:  status,
		Deleted: status == "deleted",
	}
	columns := []string{"status", "deleted", "updated_at"}
	if status == "deleted" {
		now := time.Now().UTC()
		record.DeletedAt = &now
		columns = append(columns, "deleted_at")
	}
	if _, err := r.engine.Context(ctx).
		Where("task_id = ?", taskID).
		Cols(columns...).
		Update(record); err != nil {
		r.log.Error(err.Error())
		return err
	}
	return nil
}

// GetArchive 读取已有任务记录中的归档状态；没有任务记录或尚未尝试归档时返回 found=false。
func (r *XORMTaskRepository) GetArchive(
	ctx context.Context,
	taskID string,
) (models.VideoArchive, bool, error) {
	var record models.VideoTaskRecord
	found, err := r.engine.Context(ctx).
		Where("task_id = ? AND archive_status <> ''", taskID).
		Cols(
			"archive_status",
			"archived_video_tos_url",
			"archive_error",
			"archive_attempted_at",
			"archived_at",
		).
		Get(&record)
	if err != nil {
		r.log.Error(err.Error())
		return models.VideoArchive{}, false, err
	}
	if !found {
		return models.VideoArchive{}, false, nil
	}
	return models.VideoArchive{
		Status:      record.ArchiveStatus,
		TOSURL:      record.ArchivedVideoTOSURL,
		Error:       record.ArchiveError,
		AttemptedAt: record.ArchiveAttemptedAt,
		ArchivedAt:  record.ArchivedAt,
		Recorded:    true,
	}, true, nil
}

// UpdateArchive 更新已有任务的独立归档字段，不覆盖 MiniMax 状态和临时产物地址。
func (r *XORMTaskRepository) UpdateArchive(
	ctx context.Context,
	taskID string,
	archive models.VideoArchive,
) (bool, error) {
	now := time.Now().UTC()
	if archive.AttemptedAt == nil {
		archive.AttemptedAt = &now
	}
	record := &models.VideoTaskRecord{
		ArchiveStatus:      archive.Status,
		ArchiveError:       archive.Error,
		ArchiveAttemptedAt: archive.AttemptedAt,
	}
	columns := []string{"archive_status", "archive_error", "archive_attempted_at", "updated_at"}
	if archive.Status == "succeeded" {
		if archive.ArchivedAt == nil {
			archive.ArchivedAt = &now
		}
		record.ArchivedVideoTOSURL = archive.TOSURL
		record.ArchivedAt = archive.ArchivedAt
		columns = append(columns, "archived_video_tos_url", "archived_at")
	}
	affected, err := r.engine.Context(ctx).
		Where("task_id = ?", taskID).
		Cols(columns...).
		Update(record)
	if err != nil {
		r.log.Error(err.Error())
		return false, err
	}
	return affected > 0, nil
}

// updateTask 序列化并写入一个官方任务快照。
func (r *XORMTaskRepository) updateTask(ctx context.Context, task models.VideoTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		r.log.Error(err.Error())
		return err
	}
	now := time.Now().UTC()
	record := &models.VideoTaskRecord{
		Model:             task.Model,
		Status:            task.Status,
		Resolution:        task.Resolution,
		Ratio:             task.Ratio,
		Duration:          task.Duration,
		TaskType:          task.TaskType,
		Modality:          task.Modality,
		ResponsePayload:   string(data),
		VideoURL:          task.Content.URL,
		PromptTokens:      task.Usage.PromptTokens,
		CompletionTokens:  task.Usage.CompletionTokens,
		TotalTokens:       task.Usage.TotalTokens,
		TotalSeconds:      task.Usage.TotalSeconds,
		InputSeconds:      task.Usage.InputSeconds,
		OutputSeconds:     task.Usage.OutputSeconds,
		InputImageCount:   task.Usage.InputImageCount,
		InputAudioSeconds: task.Usage.InputAudioSeconds,
		ProviderCreatedAt: task.CreatedAt,
		ProviderUpdatedAt: task.UpdatedAt,
		LastSyncedAt:      &now,
	}
	if task.Error != nil {
		record.ErrorCode = task.Error.Code
		record.ErrorMessage = task.Error.Message
	}
	columns := []string{
		"model",
		"status",
		"resolution",
		"ratio",
		"duration",
		"task_type",
		"modality",
		"response_payload",
		"prompt_tokens",
		"completion_tokens",
		"total_tokens",
		"total_seconds",
		"input_seconds",
		"output_seconds",
		"input_image_count",
		"input_audio_seconds",
		"provider_created_at",
		"provider_updated_at",
		"last_synced_at",
		"updated_at",
	}
	if task.Content.URL != "" {
		columns = append(columns, "video_url")
	}
	if task.Error != nil {
		columns = append(columns, "error_code", "error_message")
	}
	if _, err = r.engine.Context(ctx).
		Where("task_id = ?", task.ID).
		Cols(columns...).
		Update(record); err != nil {
		r.log.Error(err.Error())
		return err
	}
	return nil
}

// stringValue 安全读取数据库记录使用的可选字符串。
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
