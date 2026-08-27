package config

// MCPConfig 保存 MCP 协议下公开的视频任务工具配置。
type MCPConfig struct {
	// Tools 保存每个 MiniMax-H3 工具的启停开关。
	Tools ToolConfig `yaml:"tools"`
}

// ToolConfig 保存 MiniMax-H3 视频任务工具的启停开关。
type ToolConfig struct {
	// ValidateVideoTask 控制是否公开请求预检工具。
	ValidateVideoTask FeatureSwitch `yaml:"validate_video_task"`
	// CreateVideoTask 控制是否公开任务创建工具。
	CreateVideoTask FeatureSwitch `yaml:"create_video_task"`
	// GetVideoTask 控制是否公开单任务查询工具。
	GetVideoTask FeatureSwitch `yaml:"get_video_task"`
	// WaitVideoTask 控制是否公开有界等待工具。
	WaitVideoTask FeatureSwitch `yaml:"wait_video_task"`
	// ListVideoTasks 控制是否公开任务列表工具。
	ListVideoTasks FeatureSwitch `yaml:"list_video_tasks"`
	// DeleteVideoTask 控制是否公开任务删除或取消工具。
	DeleteVideoTask FeatureSwitch `yaml:"delete_video_task"`
	// ValidateVideoUpscaleTask 控制是否公开视频超分请求预检工具。
	ValidateVideoUpscaleTask FeatureSwitch `yaml:"validate_video_upscale_task"`
	// CreateVideoUpscaleTask 控制是否公开视频超分任务创建工具。
	CreateVideoUpscaleTask FeatureSwitch `yaml:"create_video_upscale_task"`
	// WaitVideoUpscaleTask 控制是否公开视频超分任务等待工具。
	WaitVideoUpscaleTask FeatureSwitch `yaml:"wait_video_upscale_task"`
	// ArchiveVideoTask 控制是否公开成功生成视频的 TOS 归档工具。
	ArchiveVideoTask FeatureSwitch `yaml:"archive_video_task"`
	// CreateVideoUploadURL 控制是否公开受限 TOS 视频上传地址工具。
	CreateVideoUploadURL FeatureSwitch `yaml:"create_video_upload_url"`
	// CreateImageUploadURL 控制是否公开受限 TOS 图片上传地址工具。
	CreateImageUploadURL FeatureSwitch `yaml:"create_image_upload_url"`
	// CreateAudioUploadURL 控制是否公开受限 TOS 音频上传地址工具。
	CreateAudioUploadURL FeatureSwitch `yaml:"create_audio_upload_url"`
}

// FeatureSwitch 是只有启停开关的 MCP 能力配置。
type FeatureSwitch struct {
	// Enabled 表示是否向 MCP 客户端公开对应能力。
	Enabled bool `yaml:"enabled"`
}

// DefaultMCPConfig 返回默认启用全部 MiniMax-H3 工具的配置。
func DefaultMCPConfig() MCPConfig {
	enabled := FeatureSwitch{Enabled: true}
	return MCPConfig{
		Tools: ToolConfig{
			ValidateVideoTask:        enabled,
			CreateVideoTask:          enabled,
			GetVideoTask:             enabled,
			WaitVideoTask:            enabled,
			ListVideoTasks:           enabled,
			DeleteVideoTask:          enabled,
			ValidateVideoUpscaleTask: enabled,
			CreateVideoUpscaleTask:   enabled,
			WaitVideoUpscaleTask:     enabled,
			ArchiveVideoTask:         enabled,
			CreateVideoUploadURL:     enabled,
			CreateImageUploadURL:     enabled,
			CreateAudioUploadURL:     enabled,
		},
	}
}
