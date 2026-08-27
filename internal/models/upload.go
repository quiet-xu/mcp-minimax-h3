package models

import "time"

// CreateVideoUploadURLInput 是申请一次受限 TOS 视频上传权限的输入。
type CreateVideoUploadURLInput struct {
	// FileName 是用于识别视频格式的原始文件名，不会直接成为 TOS 对象键。
	FileName string `json:"file_name" jsonschema:"视频文件名，支持 MiniMax-H3 接受的 .mp4 或 .mov，不得包含路径"`
	// ContentLength 是客户端将通过 PUT 上传的准确字节数，不能超过服务端视频大小上限。
	ContentLength int64 `json:"content_length" jsonschema:"待上传视频的准确字节数，必须大于 0"`
	// ContentType 是可选 MIME 类型；留空时按文件扩展名推导，非空时必须与扩展名匹配。
	ContentType string `json:"content_type,omitempty" jsonschema:"可选视频 MIME 类型，留空时按文件扩展名推导"`
}

// CreateImageUploadURLInput 是申请一次受限 TOS 图片上传权限的输入。
type CreateImageUploadURLInput struct {
	// FileName 是用于识别图片格式的原始文件名，不会直接成为 TOS 对象键。
	FileName string `json:"file_name" jsonschema:"图片文件名，支持 MiniMax-H3 接受的 JPEG、PNG、WebP、HEIC 或 HEIF，不得包含路径"`
	// ContentLength 是客户端将通过 PUT 上传的准确字节数，不能超过服务端图片大小上限。
	ContentLength int64 `json:"content_length" jsonschema:"待上传图片的准确字节数，必须大于 0"`
	// ContentType 是可选 MIME 类型；留空时按文件扩展名推导，非空时必须与扩展名匹配。
	ContentType string `json:"content_type,omitempty" jsonschema:"可选图片 MIME 类型，留空时按文件扩展名推导"`
}

// CreateAudioUploadURLInput 是申请一次受限 TOS 音频上传权限的输入。
type CreateAudioUploadURLInput struct {
	// FileName 是用于识别音频格式的原始文件名，不会直接成为 TOS 对象键。
	FileName string `json:"file_name" jsonschema:"音频文件名，支持 .mp3 或 .wav，不得包含路径"`
	// ContentLength 是客户端将通过 PUT 上传的准确字节数，不能超过服务端音频大小上限。
	ContentLength int64 `json:"content_length" jsonschema:"待上传音频的准确字节数，必须大于 0"`
	// ContentType 是可选 MIME 类型；留空时按文件扩展名推导，非空时必须与扩展名匹配。
	ContentType string `json:"content_type,omitempty" jsonschema:"可选音频 MIME 类型，MP3 支持 audio/mpeg 或 audio/mp3，WAV 使用 audio/wav"`
}

// CreateVideoUploadURLOutput 是客户端直接上传 TOS 所需的完整信息。
type CreateVideoUploadURLOutput struct {
	// HTTPMethod 是调用临时上传地址时必须使用的 HTTP 方法，固定为 PUT。
	HTTPMethod string `json:"http_method" jsonschema:"上传时必须使用的 HTTP 方法，固定为 PUT"`
	// UploadURL 是仅允许写入单个随机对象的短期 TOS 预签名地址。
	UploadURL string `json:"upload_url" jsonschema:"短期有效的 TOS PUT 预签名上传地址"`
	// Headers 是上传请求必须原样携带的已签名 HTTP 请求头。
	Headers map[string]string `json:"headers" jsonschema:"上传请求必须原样携带的已签名 HTTP 请求头"`
	// TOSURL 是上传成功后可交给超分工具使用的永久对象地址。
	TOSURL string `json:"tos_url" jsonschema:"上传成功后的永久 tos:// 对象地址"`
	// PermanentURL 是上传成功后的稳定 HTTPS 对象地址，可作为 MiniMax-H3 reference_video 输入。
	PermanentURL string `json:"permanent_url" jsonschema:"上传成功后的稳定 HTTPS 对象地址，能否读取取决于 Bucket 权限"`
	// ObjectKey 是服务端固定前缀下生成的随机 TOS 对象键。
	ObjectKey string `json:"object_key" jsonschema:"服务端生成的随机 TOS 对象键"`
	// ExpiresAt 是临时上传地址的 UTC 失效时间。
	ExpiresAt time.Time `json:"expires_at" jsonschema:"临时上传地址的 UTC 失效时间"`
}

// CreateImageUploadURLOutput 是客户端直接上传图片到 TOS 所需的完整信息。
type CreateImageUploadURLOutput struct {
	// HTTPMethod 是调用临时上传地址时必须使用的 HTTP 方法，固定为 PUT。
	HTTPMethod string `json:"http_method" jsonschema:"上传时必须使用的 HTTP 方法，固定为 PUT"`
	// UploadURL 是仅允许写入单个随机图片对象的短期 TOS 预签名地址。
	UploadURL string `json:"upload_url" jsonschema:"短期有效的 TOS PUT 预签名上传地址"`
	// Headers 是上传请求必须原样携带的已签名 HTTP 请求头。
	Headers map[string]string `json:"headers" jsonschema:"上传请求必须原样携带的已签名 HTTP 请求头"`
	// TOSURL 是上传成功后的永久 TOS 对象地址。
	TOSURL string `json:"tos_url" jsonschema:"上传成功后的永久 tos:// 对象地址"`
	// PermanentURL 是上传成功后的稳定 HTTPS 对象地址，读取权限由 Bucket 策略决定。
	PermanentURL string `json:"permanent_url" jsonschema:"上传成功后的稳定 HTTPS 对象地址，能否读取取决于 Bucket 权限"`
	// ObjectKey 是服务端固定图片前缀下生成的随机 TOS 对象键。
	ObjectKey string `json:"object_key" jsonschema:"服务端生成的随机图片对象键"`
	// ExpiresAt 是临时上传地址的 UTC 失效时间，不影响永久对象地址。
	ExpiresAt time.Time `json:"expires_at" jsonschema:"临时上传地址的 UTC 失效时间"`
}

// CreateAudioUploadURLOutput 是客户端直接上传音频到 TOS 所需的完整信息。
type CreateAudioUploadURLOutput struct {
	// HTTPMethod 是调用临时上传地址时必须使用的 HTTP 方法，固定为 PUT。
	HTTPMethod string `json:"http_method" jsonschema:"上传时必须使用的 HTTP 方法，固定为 PUT"`
	// UploadURL 是仅允许写入单个随机音频对象的短期 TOS 预签名地址。
	UploadURL string `json:"upload_url" jsonschema:"短期有效的 TOS PUT 预签名上传地址"`
	// Headers 是上传请求必须原样携带的已签名 HTTP 请求头。
	Headers map[string]string `json:"headers" jsonschema:"上传请求必须原样携带的已签名 HTTP 请求头"`
	// TOSURL 是上传成功后的永久 TOS 对象地址。
	TOSURL string `json:"tos_url" jsonschema:"上传成功后的永久 tos:// 对象地址"`
	// PermanentURL 是上传成功后的稳定 HTTPS 对象地址，读取权限由 Bucket 策略决定。
	PermanentURL string `json:"permanent_url" jsonschema:"上传成功后的稳定 HTTPS 对象地址，能否读取取决于 Bucket 权限"`
	// ObjectKey 是服务端固定音频前缀下生成的随机 TOS 对象键。
	ObjectKey string `json:"object_key" jsonschema:"服务端生成的随机音频对象键"`
	// ExpiresAt 是临时上传地址的 UTC 失效时间，不影响永久对象地址。
	ExpiresAt time.Time `json:"expires_at" jsonschema:"临时上传地址的 UTC 失效时间"`
}

// UploadSignInput 是服务层交给 TOS 签名适配器的受控媒体上传参数。
type UploadSignInput struct {
	// ObjectKey 是已经限定在服务端上传前缀下的随机对象键。
	ObjectKey string
	// ContentLength 是签名绑定的准确上传字节数。
	ContentLength int64
	// ContentType 是签名绑定的媒体 MIME 类型。
	ContentType string
	// ExpiresSeconds 是预签名地址的有效秒数。
	ExpiresSeconds int
}

// VideoUploadSignInput 是 UploadSignInput 的兼容别名。
type VideoUploadSignInput = UploadSignInput

// UploadSignature 保存官方 TOS SDK 生成的媒体上传地址和已签名请求头。
type UploadSignature struct {
	// UploadURL 是官方 SDK 生成的 PUT 预签名地址。
	UploadURL string
	// Headers 是签名覆盖且客户端必须携带的请求头。
	Headers map[string]string
	// ExpiresAt 是从官方签名参数推导出的准确 UTC 失效时间。
	ExpiresAt time.Time
}

// VideoUploadSignature 是 UploadSignature 的兼容别名。
type VideoUploadSignature = UploadSignature
