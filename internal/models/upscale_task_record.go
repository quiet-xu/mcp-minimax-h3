package models

import "time"

// VideoUpscaleTaskRecord 是 PostgreSQL 中持久化的 LAS 视频超分任务记录。
//
// LAS 仍是任务状态的唯一事实来源；该记录只用于审计、检索和故障排查，
// 不驱动后台轮询，也不改变供应商任务状态。
type VideoUpscaleTaskRecord struct {
	// ID 是 PostgreSQL 自增主键。
	ID int64 `xorm:"pk autoincr 'id'"`
	// TaskID 是 LAS 返回的全局异步任务标识。
	TaskID string `xorm:"varchar(128) notnull unique 'task_id'"`
	// Status 是最近一次同步到的 LAS 任务状态。
	Status string `xorm:"varchar(32) notnull index 'status'"`
	// VideoURL 是提交给 LAS 的输入视频地址。
	VideoURL string `xorm:"TEXT 'video_url'"`
	// Resolution 是调用方请求的 1080p 或 4k 清晰度档位。
	Resolution string `xorm:"varchar(16) 'resolution'"`
	// TargetWidth 是提交给 LAS 的目标宽度像素。
	TargetWidth int `xorm:"'target_width'"`
	// TargetHeight 是提交给 LAS 的目标高度像素。
	TargetHeight int `xorm:"'target_height'"`
	// OutputTOSPath 是服务端固定配置的 LAS 输出目录。
	OutputTOSPath string `xorm:"TEXT 'output_tos_path'"`
	// OutputBasename 是避免重复任务覆盖结果的唯一文件名基底。
	OutputBasename string `xorm:"varchar(128) 'output_basename'"`
	// BusinessCode 是 LAS 最近一次返回的业务码。
	BusinessCode string `xorm:"varchar(128) 'business_code'"`
	// ErrorMessage 是 LAS 最近一次返回的业务错误信息。
	ErrorMessage string `xorm:"TEXT 'error_message'"`
	// RequestPayload 是配置允许时保存的完整 LAS 提交参数 JSON。
	RequestPayload string `xorm:"TEXT 'request_payload'"`
	// ResponsePayload 是最近一次 LAS 创建或 Poll 快照 JSON。
	ResponsePayload string `xorm:"TEXT 'response_payload'"`
	// OutputVideoTOSURL 是 LAS 返回的结果视频 TOS 地址。
	OutputVideoTOSURL string `xorm:"TEXT 'output_video_tos_url'"`
	// OutputVideoURL 是 LAS 返回的临时预签名下载地址。
	OutputVideoURL string `xorm:"TEXT 'output_video_url'"`
	// Processed 表示 LAS 是否实际执行了超分处理。
	Processed *bool `xorm:"'processed'"`
	// ProviderSubmitTime 是 LAS 返回的 ISO 8601 提交时间。
	ProviderSubmitTime string `xorm:"varchar(64) 'provider_submit_time'"`
	// ProviderEndTime 是 LAS 返回的 ISO 8601 结束时间。
	ProviderEndTime string `xorm:"varchar(64) 'provider_end_time'"`
	// LastSyncedAt 是最后一次从 LAS 刷新记录的时间。
	LastSyncedAt *time.Time `xorm:"'last_synced_at'"`
	// CreatedAt 是本地记录创建时间，由 XORM 自动填写。
	CreatedAt time.Time `xorm:"created notnull 'created_at'"`
	// UpdatedAt 是本地记录更新时间，由 XORM 自动维护。
	UpdatedAt time.Time `xorm:"updated notnull 'updated_at'"`
}

// TableName 返回稳定的视频超分任务记录表名。
func (VideoUpscaleTaskRecord) TableName() string {
	return "minimax_h3_video_upscale_task_records"
}
