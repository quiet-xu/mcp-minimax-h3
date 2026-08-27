package models

const (
	// VideoUpscaleResolution1080P 是视频超分工具支持的 1080p 目标档位。
	VideoUpscaleResolution1080P = "1080p"
	// VideoUpscaleResolution4K 是视频超分工具支持的 4K 目标档位。
	VideoUpscaleResolution4K = "4k"
	// VideoUpscaleQualityCompatible 是固定输出 H.264 的兼容质量模式。
	VideoUpscaleQualityCompatible = "compatible"
)

// VideoUpscaleTaskInput 是视频超分预检和创建工具共用的最小输入。
type VideoUpscaleTaskInput struct {
	// VideoURL 是待超分的公网 HTTP(S) 或 TOS 视频地址。
	VideoURL string `json:"video_url" jsonschema:"待超分的公网 HTTP(S) 或 TOS 视频地址"`
	// Resolution 是目标清晰度，仅支持 1080p 或 4k。
	Resolution string `json:"resolution" jsonschema:"目标清晰度，仅支持 1080p 或 4k"`
}

// ValidateVideoUpscaleTaskOutput 是无网络、无计费的视频超分预检结果。
type ValidateVideoUpscaleTaskOutput struct {
	// Valid 表示输入和服务端输出目录是否通过契约预检。
	Valid bool `json:"valid" jsonschema:"输入和输出目录是否通过契约预检"`
	// Issues 是一次返回的全部可修正问题。
	Issues []ValidationIssue `json:"issues" jsonschema:"全部已发现问题"`
	// TargetWidth 是目标视频宽度像素。
	TargetWidth int `json:"target_width,omitempty" jsonschema:"目标视频宽度像素"`
	// TargetHeight 是目标视频高度像素。
	TargetHeight int `json:"target_height,omitempty" jsonschema:"目标视频高度像素"`
	// OutputTOSPath 是服务端固定配置的 LAS 输出目录。
	OutputTOSPath string `json:"output_tos_path,omitempty" jsonschema:"服务端固定配置的 LAS 输出目录"`
	// PreserveAudio 表示 LAS 请求固定保留原视频音频。
	PreserveAudio bool `json:"preserve_audio" jsonschema:"是否固定保留原视频音频"`
	// QualityMode 是固定使用的 LAS 输出质量模式。
	QualityMode string `json:"quality_mode" jsonschema:"LAS 输出质量模式"`
}

// VideoUpscaleSubmitInput 是 Service 交给 LAS Client 的已预检请求。
type VideoUpscaleSubmitInput struct {
	// VideoUpscaleTaskInput 保存调用方提供的视频和清晰度。
	VideoUpscaleTaskInput
	// TargetWidth 是提交给 LAS 的目标宽度像素。
	TargetWidth int `json:"target_width"`
	// TargetHeight 是提交给 LAS 的目标高度像素。
	TargetHeight int `json:"target_height"`
	// OutputTOSPath 是提交给 LAS 的服务端固定输出目录。
	OutputTOSPath string `json:"output_tos_path"`
	// OutputBasename 是避免并发任务结果覆盖的唯一文件名基底。
	OutputBasename string `json:"output_basename"`
}

// CreateVideoUpscaleTaskOutput 是 LAS Submit 成功后的任务元信息。
type CreateVideoUpscaleTaskOutput struct {
	// TaskID 是后续 Poll 和等待使用的 LAS 异步任务标识。
	TaskID string `json:"task_id" jsonschema:"LAS 异步任务标识"`
	// TaskStatus 是 LAS 返回的初始任务状态。
	TaskStatus string `json:"task_status" jsonschema:"LAS 初始任务状态"`
	// BusinessCode 是 LAS 业务码。
	BusinessCode string `json:"business_code" jsonschema:"LAS 业务码"`
	// ErrorMessage 是 LAS 返回的业务错误信息。
	ErrorMessage string `json:"error_msg,omitempty" jsonschema:"LAS 业务错误信息"`
	// Recorded 表示任务是否成功写入 PostgreSQL。
	Recorded bool `json:"recorded" jsonschema:"任务是否成功写入 PostgreSQL"`
}

// WaitVideoUpscaleTaskInput 是有限时间轮询 LAS 超分任务的输入。
type WaitVideoUpscaleTaskInput struct {
	// TaskID 是待等待的 LAS 异步任务标识。
	TaskID string `json:"task_id" jsonschema:"LAS 异步任务标识"`
	// TimeoutSeconds 是本次最长等待秒数，省略时使用服务端默认值。
	TimeoutSeconds int `json:"timeout_seconds,omitempty" jsonschema:"本次最长等待秒数，省略时使用服务端默认值"`
	// PollIntervalSeconds 是本次轮询间隔秒数，省略时使用服务端默认值。
	PollIntervalSeconds int `json:"poll_interval_seconds,omitempty" jsonschema:"本次轮询间隔秒数，省略时使用服务端默认值"`
}

// VideoUpscaleTask 是 LAS Poll 返回的稳定任务快照。
type VideoUpscaleTask struct {
	// TaskID 是 LAS 异步任务标识。
	TaskID string `json:"task_id" jsonschema:"LAS 异步任务标识"`
	// TaskStatus 是 PENDING、RUNNING、COMPLETED、FAILED 或 TIMEOUT。
	TaskStatus string `json:"task_status" jsonschema:"LAS 任务状态"`
	// SubmitTime 是 LAS 返回的 ISO 8601 任务提交时间。
	SubmitTime string `json:"submit_time,omitempty" jsonschema:"LAS 任务提交时间"`
	// EndTime 是 LAS 返回的 ISO 8601 任务结束时间。
	EndTime string `json:"end_time,omitempty" jsonschema:"LAS 任务结束时间"`
	// BusinessCode 是 LAS 业务码。
	BusinessCode string `json:"business_code" jsonschema:"LAS 业务码"`
	// ErrorMessage 是 LAS 返回的业务错误信息。
	ErrorMessage string `json:"error_msg,omitempty" jsonschema:"LAS 业务错误信息"`
	// OutputVideoTOSURL 是输出视频的 TOS 地址。
	OutputVideoTOSURL string `json:"output_video_tos_url,omitempty" jsonschema:"输出视频的 TOS 地址"`
	// OutputVideoURL 是通常约 24 小时有效的预签名下载地址。
	OutputVideoURL string `json:"output_video_url,omitempty" jsonschema:"输出视频的临时预签名下载地址"`
	// Processed 表示 LAS 是否实际执行了超分处理。
	Processed *bool `json:"processed,omitempty" jsonschema:"LAS 是否实际执行了超分处理"`
}

// WaitVideoUpscaleTaskOutput 是本次有限等待结束后的 LAS 最新快照。
type WaitVideoUpscaleTaskOutput struct {
	// VideoUpscaleTask 是最后一次从 LAS 取得的任务快照。
	VideoUpscaleTask
	// TimedOut 表示本次 MCP 等待达到上限，LAS 任务本身不一定失败。
	TimedOut bool `json:"timed_out" jsonschema:"本次 MCP 等待是否达到上限"`
}
