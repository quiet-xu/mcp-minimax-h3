package models

import "time"

// VideoTaskRecord 是 PostgreSQL 中持久化的 MiniMax-H3 视频任务记录。
// MiniMax 仍是任务状态的唯一事实来源；该记录只用于审计、检索和故障排查。
type VideoTaskRecord struct {
	// ID 是 PostgreSQL 自增主键。
	ID int64 `xorm:"pk autoincr 'id'"`
	// TaskID 是 MiniMax 返回的全局任务标识。
	TaskID string `xorm:"varchar(128) notnull unique 'task_id'"`
	// Model 是创建任务时使用的模型名称。
	Model string `xorm:"varchar(128) notnull index 'model'"`
	// Status 是最近一次同步到的 MiniMax 状态；刚创建且尚未查询时为 submitted。
	Status string `xorm:"varchar(32) notnull index 'status'"`
	// AIGCWatermark 保存创建请求中的 AIGC 标识水印开关。
	AIGCWatermark *bool `xorm:"'aigc_watermark'"`
	// Resolution 保存创建请求或查询结果中的输出分辨率。
	Resolution string `xorm:"varchar(32) 'resolution'"`
	// Ratio 保存创建请求或查询结果中的输出宽高比。
	Ratio string `xorm:"varchar(32) 'ratio'"`
	// Duration 保存创建请求或查询结果中的视频时长秒数。
	Duration int `xorm:"'duration'"`
	// TaskType 保存 H3 共享任务类型。
	TaskType string `xorm:"varchar(32) index 'task_type'"`
	// Modality 保存任务模态。
	Modality string `xorm:"varchar(32) 'modality'"`
	// RequestPayload 保存可选的完整 MCP 创建参数 JSON。
	RequestPayload string `xorm:"TEXT 'request_payload'"`
	// ResponsePayload 保存最近一次 MiniMax 任务快照 JSON。
	ResponsePayload string `xorm:"TEXT 'response_payload'"`
	// VideoURL 是最近一次同步到的生成视频临时地址。
	VideoURL string `xorm:"TEXT 'video_url'"`
	// ArchiveStatus 是最近一次 TOS 归档结果，可选 succeeded 或 failed。
	ArchiveStatus string `xorm:"varchar(32) index 'archive_status'"`
	// ArchivedVideoTOSURL 是成功归档后的永久 TOS 视频地址。
	ArchivedVideoTOSURL string `xorm:"TEXT 'archived_video_tos_url'"`
	// ArchiveError 是最近一次归档失败的安全摘要，不包含 MiniMax 临时地址。
	ArchiveError string `xorm:"TEXT 'archive_error'"`
	// ArchiveAttemptedAt 是最近一次自动或显式归档尝试时间。
	ArchiveAttemptedAt *time.Time `xorm:"'archive_attempted_at'"`
	// ArchivedAt 是最近一次成功确认归档对象存在的时间。
	ArchivedAt *time.Time `xorm:"'archived_at'"`
	// ErrorCode 是最近一次同步到的 MiniMax 任务错误代码。
	ErrorCode string `xorm:"varchar(128) 'error_code'"`
	// ErrorMessage 是最近一次同步到的 MiniMax 任务错误消息。
	ErrorMessage string `xorm:"TEXT 'error_message'"`
	// PromptTokens 是最近一次同步到的输入令牌数。
	PromptTokens int `xorm:"notnull default 0 'prompt_tokens'"`
	// CompletionTokens 是最近一次同步到的输出令牌数。
	CompletionTokens int `xorm:"notnull default 0 'completion_tokens'"`
	// TotalTokens 是最近一次同步到的总令牌数。
	TotalTokens int `xorm:"notnull default 0 'total_tokens'"`
	// TotalSeconds 是最近一次同步到的计量总秒数。
	TotalSeconds int `xorm:"notnull default 0 'total_seconds'"`
	// InputSeconds 是最近一次同步到的输入媒体计量秒数。
	InputSeconds int `xorm:"notnull default 0 'input_seconds'"`
	// OutputSeconds 是最近一次同步到的输出视频计量秒数。
	OutputSeconds int `xorm:"notnull default 0 'output_seconds'"`
	// InputImageCount 是最近一次同步到的输入图片数量。
	InputImageCount int `xorm:"notnull default 0 'input_image_count'"`
	// InputAudioSeconds 是最近一次同步到的输入音频秒数。
	InputAudioSeconds int `xorm:"notnull default 0 'input_audio_seconds'"`
	// ProviderCreatedAt 是 MiniMax 返回的任务创建 Unix 时间戳。
	ProviderCreatedAt int64 `xorm:"index 'provider_created_at'"`
	// ProviderUpdatedAt 是 MiniMax 返回的任务更新 Unix 时间戳。
	ProviderUpdatedAt int64 `xorm:"'provider_updated_at'"`
	// LastSyncedAt 是最后一次从 MiniMax 刷新记录的时间。
	LastSyncedAt *time.Time `xorm:"'last_synced_at'"`
	// Deleted 表示 MiniMax 取消或删除接口是否已成功返回。
	Deleted bool `xorm:"notnull default false index 'deleted'"`
	// DeletedAt 是成功调用 MiniMax 取消或删除接口的时间。
	DeletedAt *time.Time `xorm:"'deleted_at'"`
	// CreatedAt 是本地记录创建时间，由 XORM 自动填写。
	CreatedAt time.Time `xorm:"created notnull 'created_at'"`
	// UpdatedAt 是本地记录更新时间，由 XORM 自动维护。
	UpdatedAt time.Time `xorm:"updated notnull 'updated_at'"`
}

// TableName 返回稳定的 PostgreSQL 任务记录表名。
func (VideoTaskRecord) TableName() string {
	return "minimax_h3_video_task_records"
}
