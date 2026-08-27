// Package models 定义 MCP 工具与 MiniMax-H3 视频任务之间的稳定业务协议。
package models

import "time"

const (
	// MiniMaxH3ModelID 是 MiniMax 视频生成 V2 接口当前支持的模型名称。
	MiniMaxH3ModelID = "MiniMax-H3"
)

// CreateVideoTaskInput 是创建 MiniMax-H3 视频生成任务的输入。
// 服务不开放 callback_url，避免调用方借供应商回调访问未经审核的网络地址。
type CreateVideoTaskInput struct {
	// Model 是视频生成模型，当前仅支持 MiniMax-H3。
	Model string `json:"model" jsonschema:"视频生成模型，当前仅支持 MiniMax-H3"`
	// Content 是多模态输入，必须包含且只能包含一个非空文本项。
	Content []ContentItem `json:"content" jsonschema:"多模态输入，必须包含且只能包含一个非空文本项"`
	// Resolution 是输出分辨率，必填，可选 768P 或 2K。
	Resolution string `json:"resolution" jsonschema:"输出分辨率，必填，可选 768P 或 2K"`
	// Duration 是输出时长秒数，必填，取值 4 至 15。
	Duration int `json:"duration" jsonschema:"输出时长秒数，必填，取值 4 至 15"`
	// Ratio 是输出宽高比；不同生成场景对 adaptive 的要求不同。
	Ratio *string `json:"ratio,omitempty" jsonschema:"输出宽高比，可选 adaptive、21:9、16:9、4:3、1:1、3:4 或 9:16"`
	// AIGCWatermark 表示是否添加 AIGC 标识水印，省略时默认 false。
	AIGCWatermark *bool `json:"aigc_watermark,omitempty" jsonschema:"是否添加 AIGC 标识水印，默认 false"`
}

// ValidateVideoTaskInput 是请求预检工具的输入，与创建任务输入完全相同。
type ValidateVideoTaskInput = CreateVideoTaskInput

// ContentItem 是文本、图片、视频或音频中的一项生成输入。
type ContentItem struct {
	// Type 是内容类型，可选 text、image_url、video_url 或 audio_url。
	Type string `json:"type" jsonschema:"内容类型，可选 text、image_url、video_url 或 audio_url"`
	// Text 是 type=text 时使用的非空提示词。
	Text *string `json:"text,omitempty" jsonschema:"type 为 text 时使用的非空提示词"`
	// ImageURL 是 type=image_url 时使用的图片地址对象。
	ImageURL *ImageURL `json:"image_url,omitempty" jsonschema:"type 为 image_url 时使用的图片地址对象"`
	// VideoURL 是 type=video_url 时使用的视频地址对象。
	VideoURL *VideoURL `json:"video_url,omitempty" jsonschema:"type 为 video_url 时使用的视频地址对象"`
	// AudioURL 是 type=audio_url 时使用的音频地址对象。
	AudioURL *AudioURL `json:"audio_url,omitempty" jsonschema:"type 为 audio_url 时使用的音频地址对象"`
	// Role 是媒体用途；文本项不允许填写。
	Role *string `json:"role,omitempty" jsonschema:"媒体用途，可选 first_frame、last_frame、reference_image、reference_video 或 reference_audio"`
}

// ImageURL 保存图片的公网 HTTP(S) 或 data URL。
type ImageURL struct {
	// URL 是图片资源地址；Base64 数据会计入 64 MB 请求体上限。
	URL string `json:"url" jsonschema:"图片公网 HTTP(S) 或 data URL"`
}

// VideoURL 保存参考视频的公网 HTTP(S) URL。
type VideoURL struct {
	// URL 是视频资源地址，MiniMax-H3 不接受视频 data URL。
	URL string `json:"url" jsonschema:"参考视频公网 HTTP(S) URL"`
}

// AudioURL 保存参考音频的公网 HTTP(S) 或 data URL。
type AudioURL struct {
	// URL 是音频资源地址；Base64 数据会计入 64 MB 请求体上限。
	URL string `json:"url" jsonschema:"参考音频公网 HTTP(S) 或 data URL"`
}

// ValidationIssue 描述一个可由调用方修正的请求问题。
type ValidationIssue struct {
	// Field 是问题对应的 JSON 字段路径。
	Field string `json:"field" jsonschema:"问题对应的 JSON 字段路径"`
	// Code 是供程序稳定判断的问题代码。
	Code string `json:"code" jsonschema:"稳定的问题代码"`
	// Message 是面向调用方的中文问题说明。
	Message string `json:"message" jsonschema:"问题说明"`
}

// ValidateVideoTaskOutput 是纯本地预检结果，不会创建或计费。
type ValidateVideoTaskOutput struct {
	// Valid 表示请求是否通过当前服务的契约预检。
	Valid bool `json:"valid" jsonschema:"请求是否通过契约预检"`
	// Issues 是全部已发现问题；合法时为空数组。
	Issues []ValidationIssue `json:"issues" jsonschema:"全部已发现问题"`
}

// CreateVideoTaskOutput 是 MiniMax 创建任务后返回的标识。
type CreateVideoTaskOutput struct {
	// ID 是后续查询、等待和取消或删除时使用的任务标识。
	ID string `json:"task_id" jsonschema:"MiniMax 视频生成任务标识"`
	// Recorded 表示任务是否已成功写入 PostgreSQL 任务记录表。
	Recorded bool `json:"recorded" jsonschema:"任务是否已成功写入 PostgreSQL 任务记录表"`
}

// GetVideoTaskInput 是查询单个视频任务的输入。
type GetVideoTaskInput struct {
	// ID 是待查询的视频生成任务标识。
	ID string `json:"task_id" jsonschema:"MiniMax 视频生成任务标识"`
}

// WaitVideoTaskInput 是有界轮询单个视频任务的输入。
type WaitVideoTaskInput struct {
	// ID 是待等待的视频生成任务标识。
	ID string `json:"task_id" jsonschema:"MiniMax 视频生成任务标识"`
	// TimeoutSeconds 是本次最长等待秒数，不能超过服务端配置上限。
	TimeoutSeconds int `json:"timeout_seconds,omitempty" jsonschema:"本次最长等待秒数，省略时使用服务端默认值"`
	// PollIntervalSeconds 是本次轮询间隔秒数。
	PollIntervalSeconds int `json:"poll_interval_seconds,omitempty" jsonschema:"本次轮询间隔秒数，省略时使用服务端默认值"`
}

// WaitVideoTaskOutput 是有界等待结束时的最新任务快照。
type WaitVideoTaskOutput struct {
	// VideoTask 是最后一次从 MiniMax 收到的任务数据。
	VideoTask
	// TimedOut 表示工具因达到本次等待上限而返回。
	TimedOut bool `json:"timed_out" jsonschema:"是否因达到本次等待上限而返回"`
}

// ListVideoTasksInput 是分页查询最近七天视频任务的输入。
type ListVideoTasksInput struct {
	// PageNum 是从 1 开始的页码。
	PageNum *int `json:"page_num,omitempty" jsonschema:"页码，从 1 开始"`
	// PageSize 是每页任务数量。
	PageSize *int `json:"page_size,omitempty" jsonschema:"每页任务数量"`
	// Filter 是可选任务过滤条件。
	Filter *VideoTaskFilter `json:"filter,omitempty" jsonschema:"可选任务过滤条件"`
}

// VideoTaskFilter 是 MiniMax-H3 共享任务列表支持的过滤条件。
type VideoTaskFilter struct {
	// Status 是任务状态过滤值。
	Status *string `json:"status,omitempty" jsonschema:"可选 queued、running、succeeded、failed 或 cancelled"`
	// TaskIDs 是需要精确匹配的任务标识列表。
	TaskIDs []string `json:"task_ids,omitempty" jsonschema:"需要精确匹配的任务标识列表"`
	// Model 是模型过滤值，当前仅支持 MiniMax-H3。
	Model *string `json:"model,omitempty" jsonschema:"模型过滤值，当前仅支持 MiniMax-H3"`
	// TaskType 是任务类型过滤值。
	TaskType *string `json:"task_type,omitempty" jsonschema:"可选 generation、h3_context_ir 或 regeneration"`
}

// ListVideoTasksOutput 是 MiniMax 返回的分页任务集合。
type ListVideoTasksOutput struct {
	// Items 是当前页的任务快照。
	Items []VideoTask `json:"items" jsonschema:"当前页任务快照"`
	// Total 是最近七天内符合条件的任务总数。
	Total int64 `json:"total" jsonschema:"最近七天内符合条件的任务总数"`
}

// DeleteVideoTaskInput 是取消排队任务或删除历史任务的输入。
type DeleteVideoTaskInput struct {
	// ID 是待取消或删除的视频生成任务标识。
	ID string `json:"task_id" jsonschema:"MiniMax 视频生成任务标识"`
}

// DeleteVideoTaskOutput 是 MiniMax 取消或删除任务后的结果。
type DeleteVideoTaskOutput struct {
	// ID 是已处理的任务标识。
	ID string `json:"task_id" jsonschema:"已处理的视频生成任务标识"`
	// Action 是实际操作，可选 cancelled 或 deleted。
	Action string `json:"action" jsonschema:"实际操作，可选 cancelled 或 deleted"`
	// Status 是操作结果状态，可选 cancelled 或 deleted。
	Status string `json:"status" jsonschema:"操作结果状态，可选 cancelled 或 deleted"`
	// Recorded 表示操作结果是否已写入 PostgreSQL 任务记录表。
	Recorded bool `json:"recorded" jsonschema:"操作结果是否已写入 PostgreSQL 任务记录表"`
}

// ArchiveVideoTaskInput 是显式归档成功生成视频的输入。
type ArchiveVideoTaskInput struct {
	// ID 是需要归档视频产物的 MiniMax 任务标识。
	ID string `json:"task_id" jsonschema:"需要归档视频产物的 MiniMax 任务标识"`
}

// ArchiveVideoTaskOutput 是一次显式 TOS 归档操作的结果。
type ArchiveVideoTaskOutput struct {
	// ID 是已处理的 MiniMax 任务标识。
	ID string `json:"task_id" jsonschema:"已处理的 MiniMax 任务标识"`
	// VideoArchive 保存永久地址、归档状态和持久化结果。
	VideoArchive
}

// VideoArchive 保存生成视频独立于 MiniMax 任务状态的 TOS 归档结果。
type VideoArchive struct {
	// Status 是最近一次归档结果，可选 succeeded 或 failed。
	Status string `json:"status" jsonschema:"最近一次归档结果，可选 succeeded 或 failed"`
	// TOSURL 是成功归档后的永久 TOS 视频地址。
	TOSURL string `json:"tos_url,omitempty" jsonschema:"成功归档后的永久 TOS 视频地址"`
	// Error 是最近一次归档失败摘要，不包含 MiniMax 临时地址。
	Error string `json:"error,omitempty" jsonschema:"最近一次归档失败摘要"`
	// AttemptedAt 是最近一次归档尝试时间。
	AttemptedAt *time.Time `json:"attempted_at,omitempty" jsonschema:"最近一次归档尝试时间"`
	// ArchivedAt 是最近一次成功确认归档对象存在的时间。
	ArchivedAt *time.Time `json:"archived_at,omitempty" jsonschema:"最近一次成功归档时间"`
	// Recorded 表示本次归档状态是否已成功写入 PostgreSQL。
	Recorded bool `json:"recorded" jsonschema:"本次归档状态是否已成功写入 PostgreSQL"`
}

// VideoTask 是 MiniMax-H3 共享任务查询接口返回的稳定快照。
type VideoTask struct {
	// ID 是任务标识。
	ID string `json:"id" jsonschema:"视频生成任务标识"`
	// Model 是执行任务的模型名称。
	Model string `json:"model" jsonschema:"执行任务的模型名称"`
	// Status 是任务状态。
	Status string `json:"status" jsonschema:"任务状态"`
	// Error 是失败任务的错误详情。
	Error *VideoTaskError `json:"error,omitempty" jsonschema:"失败任务的错误详情"`
	// Content 是成功任务的视频产物。
	Content VideoTaskContent `json:"content,omitempty" jsonschema:"成功任务的视频产物"`
	// Archive 是服务端已知的可选 TOS 永久归档状态。
	Archive *VideoArchive `json:"archive,omitempty" jsonschema:"服务端已知的 TOS 永久归档状态"`
	// Resolution 是输出分辨率。
	Resolution string `json:"resolution,omitempty" jsonschema:"输出分辨率"`
	// Duration 是输出时长秒数。
	Duration int `json:"duration,omitempty" jsonschema:"输出时长秒数"`
	// Usage 是任务的时长、媒体数量和令牌用量。
	Usage VideoTaskUsage `json:"usage,omitempty" jsonschema:"任务用量"`
	// Ratio 是实际输出宽高比。
	Ratio string `json:"ratio,omitempty" jsonschema:"实际输出宽高比"`
	// TaskType 是任务类型，如 generation、h3_context_ir 或 regeneration。
	TaskType string `json:"task_type,omitempty" jsonschema:"任务类型"`
	// Modality 是任务模态，视频任务通常为 video。
	Modality string `json:"modality,omitempty" jsonschema:"任务模态"`
	// CreatedAt 是任务创建时间的 Unix 时间戳。
	CreatedAt int64 `json:"created_at" jsonschema:"任务创建时间的 Unix 时间戳"`
	// UpdatedAt 是任务更新时间的 Unix 时间戳。
	UpdatedAt int64 `json:"updated_at" jsonschema:"任务更新时间的 Unix 时间戳"`
}

// VideoTaskContent 保存 MiniMax 返回的任务产物地址。
type VideoTaskContent struct {
	// URL 是生成视频的临时下载地址。
	URL string `json:"url,omitempty" jsonschema:"生成视频的临时下载地址"`
}

// VideoTaskError 保存 MiniMax 任务失败原因。
type VideoTaskError struct {
	// Code 是 MiniMax 错误代码。
	Code string `json:"code" jsonschema:"MiniMax 错误代码"`
	// Message 是 MiniMax 错误消息。
	Message string `json:"message" jsonschema:"MiniMax 错误消息"`
}

// VideoTaskUsage 保存 MiniMax-H3 查询接口返回的用量字段。
type VideoTaskUsage struct {
	// TotalSeconds 是本次任务计量的总秒数。
	TotalSeconds int `json:"total_seconds,omitempty" jsonschema:"计量总秒数"`
	// InputSeconds 是输入媒体计量秒数。
	InputSeconds int `json:"input_seconds,omitempty" jsonschema:"输入计量秒数"`
	// OutputSeconds 是生成视频计量秒数。
	OutputSeconds int `json:"output_seconds,omitempty" jsonschema:"输出计量秒数"`
	// InputImageCount 是输入图片数量。
	InputImageCount int `json:"input_image_count,omitempty" jsonschema:"输入图片数量"`
	// InputAudioSeconds 是输入音频秒数。
	InputAudioSeconds int `json:"input_audio_seconds,omitempty" jsonschema:"输入音频秒数"`
	// TotalTokens 是总令牌数。
	TotalTokens int `json:"total_tokens,omitempty" jsonschema:"总令牌数"`
	// PromptTokens 是输入令牌数。
	PromptTokens int `json:"prompt_tokens,omitempty" jsonschema:"输入令牌数"`
	// CompletionTokens 是输出令牌数。
	CompletionTokens int `json:"completion_tokens,omitempty" jsonschema:"输出令牌数"`
}
