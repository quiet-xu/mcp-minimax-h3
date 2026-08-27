# mcp-minimax-h3

`mcp-minimax-h3` 是面向 Agent 的 MiniMax-H3 视频生成 MCP 服务。视频任务通过 MiniMax 开放平台 V2 API 创建和管理；可选能力包括 TOS 媒体直传、成功视频永久归档，以及火山引擎 LAS 视频超分。

视频生成实现以 MiniMax 官方文档为准：

- [创建视频生成任务](https://platform.minimax.cn/docs/api-reference/video-generation-v2-create)
- [查询任务](https://platform.minimax.cn/docs/api-reference/video-generation-v2-query)
- [查询任务列表](https://platform.minimax.cn/docs/api-reference/video-generation-v2-list)
- [取消或删除任务](https://platform.minimax.cn/docs/api-reference/video-generation-v2-delete)

## 功能

默认注册六个视频任务工具：

| 工具 | 是否访问外部服务 | 说明 |
| --- | --- | --- |
| `validate_video_task` | 否 | 本地预检 MiniMax-H3 创建参数，不创建任务、不计费 |
| `create_video_task` | MiniMax | 创建异步视频生成任务，可能产生费用 |
| `get_video_task` | MiniMax；可选 TOS | 查询最近七天内单个任务，可首次自动归档成功视频 |
| `wait_video_task` | MiniMax；可选 TOS | 在服务端边界内有限轮询任务 |
| `list_video_tasks` | MiniMax | 分页查询最近七天任务，支持官方过滤字段 |
| `delete_video_task` | MiniMax | 取消 `queued` 任务，或删除 `succeeded`、`failed` 记录 |

启用 `tos_archive` 后还会注册：

- `create_video_upload_url`
- `create_image_upload_url`
- `create_audio_upload_url`
- `archive_video_task`

启用 `las` 后还会注册：

- `validate_video_upscale_task`
- `create_video_upscale_task`
- `wait_video_upscale_task`

## 环境要求

- Go 1.25 或兼容版本；仓库约定的 Go 路径是 `/usr/local/go/bin/go`
- PostgreSQL，用于任务审计和状态快照
- MiniMax 开放平台 API Key，并已开通 MiniMax-H3 视频 API 权限
- 如启用 TOS：对应 Bucket、地域、Endpoint 和最小权限访问密钥
- 如启用 LAS：独立 LAS API Key，以及可写的 `tos://` 输出目录

## 安装

```bash
git clone https://git.qfoll.com/ling-stack/mcp-minimax-h3.git
cd mcp-minimax-h3
cp config.yaml.example config.yaml
```

编辑 `config.yaml`，至少填写 MiniMax API Key 和 PostgreSQL 连接信息：

```yaml
minimax:
  api_key: "replace-with-your-minimax-api-key"
  base_url: "https://api.minimaxi.com"
  timeout_seconds: 600

database:
  driver: "postgres"
  host: "127.0.0.1"
  port: 5432
  user: "minimax_h3"
  password: "replace-with-a-strong-password"
  name: "minimax_h3"
  ssl_mode: "disable"
```

生产环境推荐用环境变量注入敏感值：

```bash
export MINIMAX_API_KEY="your-minimax-api-key"
export MCP_MINIMAX_H3_POSTGRES_DSN="postgres://minimax_h3:password@127.0.0.1:5432/minimax_h3?sslmode=require"
export MCP_MINIMAX_H3_HTTP_BEARER_TOKEN="replace-with-a-long-random-token"
```

常用环境变量：

| 环境变量 | 配置项 |
| --- | --- |
| `MINIMAX_API_KEY` | `minimax.api_key` |
| `MCP_MINIMAX_H3_API_BASE_URL` | `minimax.base_url` |
| `MCP_MINIMAX_H3_HTTP_ADDR` | `http.addr` |
| `MCP_MINIMAX_H3_HTTP_PATH` | `http.path` |
| `MCP_MINIMAX_H3_HTTP_BEARER_TOKEN` | `http.bearer_token` |
| `MCP_MINIMAX_H3_HTTP_ALLOWED_ORIGINS` | `http.allowed_origins`，多个值用英文逗号分隔 |
| `MCP_MINIMAX_H3_POSTGRES_DSN` | 覆盖全部结构化数据库连接字段 |
| `MCP_MINIMAX_H3_TOS_ARCHIVE_ENABLED` | 启用 TOS 直传和归档 |
| `MCP_MINIMAX_H3_LAS_ENABLED` | 启用 LAS 视频超分 |

完整配置、默认行为和生产注意事项见 [`config.yaml.example`](./config.yaml.example)。

## 构建和运行

```bash
make build
./bin/mcp-minimax-h3 -config config.yaml
```

开发运行：

```bash
make run
```

默认端点：

- MCP Streamable HTTP：`http://127.0.0.1:8082/mcp`
- 健康检查：`http://127.0.0.1:8082/healthz`

进程启动时会连接 PostgreSQL；连接或自动迁移失败时不会启动服务。MiniMax 任务记录表为 `minimax_h3_video_task_records`，LAS 超分仍使用独立记录表。

## MiniMax-H3 创建参数

`validate_video_task` 与 `create_video_task` 使用相同输入。公共必填字段如下：

| 字段 | 规则 |
| --- | --- |
| `model` | 固定为 `MiniMax-H3` |
| `content` | 必须且只能包含一个非空 `text` 项，可附加媒体项 |
| `resolution` | `768P` 或 `2K` |
| `duration` | 4 至 15 的整数秒 |
| `ratio` | `adaptive`、`21:9`、`16:9`、`4:3`、`1:1`、`3:4` 或 `9:16` |
| `aigc_watermark` | 可选，默认由 MiniMax 使用 `false` |

服务刻意不开放 `callback_url`。这是服务端发起回调验证和状态推送的网络能力，若直接交给 MCP 调用方控制会扩大 SSRF 和未审核外连边界。任务等待通过 `wait_video_task` 完成。

### 文生视频

文生视频只有一个文本项，`ratio` 必填且不能为 `adaptive`：

```json
{
  "model": "MiniMax-H3",
  "content": [
    {"type": "text", "text": "清晨海边，低机位跟随一名跑者沿潮线前进"}
  ],
  "resolution": "2K",
  "duration": 5,
  "ratio": "16:9"
}
```

### 首尾帧图生视频

图片项使用 `first_frame` 或 `last_frame`；省略图片 role 时按首帧处理。首帧和尾帧各最多一张：

```json
{
  "model": "MiniMax-H3",
  "content": [
    {"type": "text", "text": "镜头缓慢推进，云层从山谷上方掠过"},
    {
      "type": "image_url",
      "image_url": {"url": "https://media.example.com/first.png"},
      "role": "first_frame"
    }
  ],
  "resolution": "2K",
  "duration": 5,
  "ratio": "adaptive"
}
```

图生视频的实际比例由输入图片决定。传入其他合法比例时 MiniMax 会忽略并按 `adaptive` 处理，建议显式填写 `adaptive`。

### 多模态参考生视频

参考图片、视频和音频分别使用 `reference_image`、`reference_video` 和 `reference_audio`：

```json
{
  "model": "MiniMax-H3",
  "content": [
    {"type": "text", "text": "人物沿用参考视频的动作节奏，声音参考音频1"},
    {
      "type": "video_url",
      "video_url": {"url": "https://media.example.com/reference.mp4"},
      "role": "reference_video"
    },
    {
      "type": "audio_url",
      "audio_url": {"url": "https://media.example.com/reference.mp3"},
      "role": "reference_audio"
    }
  ],
  "resolution": "2K",
  "duration": 5,
  "ratio": "adaptive"
}
```

多模态参考与首尾帧图生视频互斥，不能在同一请求混用。参考图片最多 9 张，参考视频最多 3 个，参考音频最多 3 个。

媒体限制：

- 图片：JPG/JPEG、PNG、WEBP、HEIC、HEIF；单文件不超过 30 MB
- 视频：MP4 或 MOV，H.264/H.265 视频编码；单文件不超过 50 MB，单段 2 至 15 秒，总时长不超过 15 秒
- 音频：WAV 或 MP3；单文件不超过 15 MB，单段 2 至 15 秒，总时长不超过 15 秒
- 整个创建请求体不超过 64 MB；大文件应使用 MiniMax 可访问的公网 HTTPS URL

本地预检能检查结构、枚举、场景互斥、数量、URL 协议、data URL MIME/Base64 和请求体大小，但不能在不下载媒体的情况下判断远程文件尺寸、分辨率、编码、帧率或时长；这些仍由调用方保证，并以 MiniMax 的权威校验结果为准。

## 查询、列表和取消或删除

创建成功返回：

```json
{"task_id":"424010985738629","recorded":true}
```

任务状态包括 `queued`、`running`、`succeeded`、`failed` 和 `cancelled`。`wait_video_task` 的 `timed_out=true` 只表示本次 MCP 调用达到等待上限，不表示任务失败或停止。

`list_video_tasks` 支持：

- `page_num`、`page_size`
- `filter.status`
- `filter.task_ids`
- `filter.model`，当前为 `MiniMax-H3`
- `filter.task_type`：`generation`、`h3_context_ir`、`regeneration`

MiniMax 查询和列表只覆盖最近七天任务。删除接口根据当前状态决定行为：`queued` 会被取消，`succeeded` 和 `failed` 会删除记录，`running` 与 `cancelled` 不可操作。

## TOS 直传与归档

MiniMax 媒体输入需要公网可访问 URL。启用 TOS 后，图片、视频和音频上传工具都会返回 `permanent_url`；只有当 Bucket 策略允许 MiniMax 从公网读取对应对象时，才能把该地址放入 `content`。生产环境应只开放专用媒体前缀，不要把整个 Bucket 设置为公共读。

建议配置：

```yaml
tos_archive:
  enabled: true
  archive_on_success: true
  endpoint: "tos-cn-beijing.volces.com"
  region: "cn-beijing"
  bucket: "your-bucket"
  prefix: "minimax-h3/archive/"
  upload_prefix: "minimax-h3/uploads/"
  image_upload_prefix: "minimax-h3/images/"
  audio_upload_prefix: "minimax-h3/audio/"
  max_video_bytes: 52428800
  max_image_bytes: 31457280
  max_audio_bytes: 15728640
```

上传地址绑定随机对象键、准确 `Content-Length`、MIME 和有效期。客户端必须按返回的 `http_method` 和 `headers` 原样执行 PUT。

MiniMax 成功任务的 `content.url` 可能是临时地址。`archive_on_success=true` 时，首次查询到 `succeeded` 会尝试归档；失败不会覆盖任务成功状态，也不会在每次查询时无限重试。使用 `archive_video_task` 可以显式重试。

## LAS 视频超分

LAS 超分是独立子系统，不属于 MiniMax API。启用后使用独立 API Key 和输出 TOS 目录：

```yaml
las:
  enabled: true
  api_key: "replace-with-your-las-api-key"
  base_url: "https://operator.las.cn-beijing.volces.com/api/v1"
  output_tos_path: "tos://your-bucket/minimax-h3-upscale/"
  timeout_seconds: 60
```

超分工具只接受 HTTP(S) 或 `tos://` 视频地址，输出档位为 `1080p` 或 `4k`。

## 安全边界

- MiniMax 计费创建请求不自动重试，避免网络错误导致重复扣费任务。
- API Key、数据库密码、TOS 密钥不应提交到 Git；生产环境使用 Secret 管理系统注入。
- MCP 对公网暴露时，应配置 TLS、强 Bearer Token、防火墙和明确的 `allowed_origins`。
- 数据库默认不保存完整创建参数；开启 `store_request_payload` 会保存提示词、媒体 URL 或 Base64，需自行满足数据合规要求。
- TOS 归档只下载 HTTPS 地址，限制重定向次数和下载字节数。
- MiniMax 错误保留 HTTP 状态、官方消息和 `request_id`，但不会记录 API Key。

## 测试

```bash
GOWORK=off /usr/local/go/bin/go test ./...
GOWORK=off /usr/local/go/bin/go vet ./...
```

默认测试使用本地 Fake 或 `httptest.Server`，不访问 MiniMax、TOS 或 LAS，不会产生费用。PostgreSQL 集成测试仅在显式设置 `TEST_POSTGRES_DSN` 时运行。
