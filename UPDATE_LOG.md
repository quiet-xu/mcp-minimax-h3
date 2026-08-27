# UPDATE_LOG

## 2026-08-27：将复制的 Seedance 视频生成实现替换为 MiniMax-H3 V2 API

- 将 Go module、进程入口、构建产物、MCP 服务名和环境变量前缀统一为 `mcp-minimax-h3`。
- 移除火山方舟内容生成 SDK 适配，改为不自动重试的 MiniMax V2 HTTP Client：
  - `POST /v2/video_generation`
  - `GET /v2/query/video_generation/{task_id}`
  - `GET /v2/query/video_generation`
  - `DELETE /v2/video_generation/{task_id}`
- 创建协议改为 `MiniMax-H3`、多模态 `content`、`768P`/`2K`、4 至 15 秒、场景相关宽高比和 `aigc_watermark`，不开放存在 SSRF 边界的 `callback_url`。
- 本地预检覆盖文生、首尾帧图生、多模态参考三类场景，校验文本必填、场景互斥、媒体 role/数量、URL、data URL、请求体 64 MB 上限和列表过滤条件。
- 查询任务结构同步 MiniMax 的 `content.url`、秒数/媒体计量、Token 用量、`task_type` 和 `modality`；取消或删除结果保留官方 `action` 与 `status`。
- PostgreSQL 视频任务表改为 `minimax_h3_video_task_records`，LAS 超分表改为 `minimax_h3_video_upscale_task_records`，记录 MiniMax-H3 创建参数、查询快照和用量字段。
- TOS 直传格式与 MiniMax-H3 媒体限制对齐：视频仅 MP4/MOV、图片仅 JPEG/PNG/WebP/HEIC/HEIF，默认视频上限 50 MiB；视频上传结果新增稳定 HTTPS `permanent_url`。
- 保留可选 TOS 归档和 LAS 视频超分能力，清理复制遗留的 Seedance/方舟接口文档与设计文档，仅保留 LAS 官方参考。
- 重写 `README.md` 与 `config.yaml.example`，补充安装、配置、环境变量、三类生成请求示例、媒体限制、任务生命周期、安全边界和测试说明。
- 新增 MiniMax HTTP 生命周期与单次计费请求测试，更新预检、路由、数据库、上传和服务测试；`go test ./...` 与 `go vet ./...` 均通过。
