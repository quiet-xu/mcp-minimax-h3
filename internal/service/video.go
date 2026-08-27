// Package service 实现 MiniMax-H3 请求预检和异步任务生命周期编排。
package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"mcp-minimax-h3/internal/client"
	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
	"mcp-minimax-h3/internal/repository"
)

// VideoService 负责无副作用预检和对 MiniMax API Client 的生命周期编排。
type VideoService struct {
	// polling 保存 wait_video_task 的默认值与最长等待边界。
	polling config.PollingConfig
	// videoClient 是唯一允许访问 MiniMax 视频任务接口的依赖。
	videoClient client.VideoClient
	// taskRepository 保存任务创建和后续状态快照。
	taskRepository repository.TaskRepository
	// archiveConfig 控制成功任务是否自动归档到固定 TOS 位置。
	archiveConfig config.TOSArchiveConfig
	// archiveClient 在归档启用时把 MiniMax 临时视频流式写入 TOS。
	archiveClient client.VideoArchiveClient
	// log 记录错误产生位置，业务错误始终原样返回。
	log *slog.Logger
}

// WithVideoArchive 为视频服务启用 TOS 归档能力；配置关闭时不会访问归档 Client。
func (s *VideoService) WithVideoArchive(
	cfg config.TOSArchiveConfig,
	archiveClient client.VideoArchiveClient,
) *VideoService {
	if cfg.Enabled && archiveClient == nil {
		panic("service: TOS 归档启用时 VideoArchiveClient 不能为空")
	}
	s.archiveConfig = cfg
	s.archiveClient = archiveClient
	return s
}

// NewVideoService 创建视频任务业务服务。
func NewVideoService(
	polling config.PollingConfig,
	videoClient client.VideoClient,
	taskRepository repository.TaskRepository,
	logger *slog.Logger,
) *VideoService {
	if videoClient == nil {
		panic("service: VideoClient 不能为空")
	}
	if taskRepository == nil {
		panic("service: TaskRepository 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &VideoService{
		polling:        polling,
		videoClient:    videoClient,
		taskRepository: taskRepository,
		log:            logger,
	}
}

// ValidateVideoTask 在本地执行创建请求预检，不调用 MiniMax 且不会产生费用。
func (s *VideoService) ValidateVideoTask(
	_ context.Context,
	input models.ValidateVideoTaskInput,
) (models.ValidateVideoTaskOutput, error) {
	return validateCreateInput(input), nil
}

// CreateVideoTask 先执行相同预检，再通过官方 SDK 创建可能计费的视频任务。
func (s *VideoService) CreateVideoTask(
	ctx context.Context,
	input models.CreateVideoTaskInput,
) (models.CreateVideoTaskOutput, error) {
	validation := validateCreateInput(input)
	if !validation.Valid {
		err := issuesError("创建请求预检失败", validation.Issues)
		s.log.Error(err.Error())
		return models.CreateVideoTaskOutput{}, err
	}
	output, err := s.videoClient.CreateTask(ctx, input)
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateVideoTaskOutput{}, err
	}
	if err = s.taskRepository.Create(ctx, input, output); err != nil {
		s.log.Error(err.Error())
		return output, nil
	}
	output.Recorded = true
	return output, nil
}

// GetVideoTask 通过官方 SDK 返回单个视频任务的最新快照。
func (s *VideoService) GetVideoTask(
	ctx context.Context,
	input models.GetVideoTaskInput,
) (models.VideoTask, error) {
	if strings.TrimSpace(input.ID) == "" {
		err := errors.New("id 不能为空")
		s.log.Error(err.Error())
		return models.VideoTask{}, err
	}
	output, err := s.videoClient.GetTask(ctx, input.ID)
	if err != nil {
		s.log.Error(err.Error())
		return models.VideoTask{}, err
	}
	s.persistTask(ctx, output)
	s.attachArchive(ctx, &output)
	return output, nil
}

// WaitVideoTask 在服务端配置的时间边界内轮询官方查询接口。
//
// 该方法不创建后台任务，也不会在工具调用返回后继续轮询。达到本次等待上限时，
// 返回最后一次任务快照并将 timed_out 标记为 true。
func (s *VideoService) WaitVideoTask(
	ctx context.Context,
	input models.WaitVideoTaskInput,
) (models.WaitVideoTaskOutput, error) {
	if strings.TrimSpace(input.ID) == "" {
		err := errors.New("id 不能为空")
		s.log.Error(err.Error())
		return models.WaitVideoTaskOutput{}, err
	}
	timeoutSeconds := input.TimeoutSeconds
	if timeoutSeconds == 0 {
		timeoutSeconds = s.polling.DefaultWaitSeconds
	}
	if timeoutSeconds < 1 || timeoutSeconds > s.polling.MaxWaitSeconds {
		err := errors.New("timeout_seconds 必须在 1 到服务端 polling.max_wait_seconds 之间")
		s.log.Error(err.Error())
		return models.WaitVideoTaskOutput{}, err
	}
	intervalSeconds := input.PollIntervalSeconds
	if intervalSeconds == 0 {
		intervalSeconds = s.polling.IntervalSeconds
	}
	if intervalSeconds < 1 || intervalSeconds > s.polling.MaxWaitSeconds {
		err := errors.New("poll_interval_seconds 必须在 1 到服务端 polling.max_wait_seconds 之间")
		s.log.Error(err.Error())
		return models.WaitVideoTaskOutput{}, err
	}

	waitContext, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	task, err := s.videoClient.GetTask(waitContext, input.ID)
	if err != nil {
		s.log.Error(err.Error())
		return models.WaitVideoTaskOutput{}, err
	}
	s.persistTask(waitContext, task)
	if isTerminalStatus(task.Status) {
		s.attachArchive(waitContext, &task)
		return models.WaitVideoTaskOutput{VideoTask: task}, nil
	}

	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			s.log.Error(err.Error())
			return models.WaitVideoTaskOutput{}, err
		case <-waitContext.Done():
			if ctx.Err() != nil {
				err = ctx.Err()
				s.log.Error(err.Error())
				return models.WaitVideoTaskOutput{}, err
			}
			return models.WaitVideoTaskOutput{VideoTask: task, TimedOut: true}, nil
		case <-ticker.C:
			task, err = s.videoClient.GetTask(waitContext, input.ID)
			if err != nil {
				s.log.Error(err.Error())
				return models.WaitVideoTaskOutput{}, err
			}
			s.persistTask(waitContext, task)
			if isTerminalStatus(task.Status) {
				s.attachArchive(waitContext, &task)
				return models.WaitVideoTaskOutput{VideoTask: task}, nil
			}
		}
	}
}

// ArchiveVideoTask 重新查询成功任务并显式执行一次幂等 TOS 归档。
func (s *VideoService) ArchiveVideoTask(
	ctx context.Context,
	input models.ArchiveVideoTaskInput,
) (models.ArchiveVideoTaskOutput, error) {
	if !s.archiveConfig.Enabled || s.archiveClient == nil {
		err := errors.New("TOS 视频归档未启用")
		s.log.Error(err.Error())
		return models.ArchiveVideoTaskOutput{}, err
	}
	input.ID = strings.TrimSpace(input.ID)
	if input.ID == "" {
		err := errors.New("id 不能为空")
		s.log.Error(err.Error())
		return models.ArchiveVideoTaskOutput{}, err
	}
	task, err := s.videoClient.GetTask(ctx, input.ID)
	if err != nil {
		s.log.Error(err.Error())
		return models.ArchiveVideoTaskOutput{}, err
	}
	s.persistTask(ctx, task)
	archive, err := s.archiveTask(ctx, task, true)
	output := models.ArchiveVideoTaskOutput{ID: task.ID, VideoArchive: archive}
	if err != nil {
		s.log.Error(err.Error())
		return output, err
	}
	return output, nil
}

// ListVideoTasks 校验分页过滤条件后，通过官方 SDK 查询视频任务。
func (s *VideoService) ListVideoTasks(
	ctx context.Context,
	input models.ListVideoTasksInput,
) (models.ListVideoTasksOutput, error) {
	issues := validateListInput(input)
	if len(issues) > 0 {
		err := issuesError("列表请求预检失败", issues)
		s.log.Error(err.Error())
		return models.ListVideoTasksOutput{}, err
	}
	output, err := s.videoClient.ListTasks(ctx, input)
	if err != nil {
		s.log.Error(err.Error())
		return models.ListVideoTasksOutput{}, err
	}
	if err = s.taskRepository.UpdateTasks(ctx, output.Items); err != nil {
		s.log.Error(err.Error())
	}
	return output, nil
}

// DeleteVideoTask 通过官方 SDK 取消排队任务或删除历史任务。
func (s *VideoService) DeleteVideoTask(
	ctx context.Context,
	input models.DeleteVideoTaskInput,
) (models.DeleteVideoTaskOutput, error) {
	if strings.TrimSpace(input.ID) == "" {
		err := errors.New("id 不能为空")
		s.log.Error(err.Error())
		return models.DeleteVideoTaskOutput{}, err
	}
	output, err := s.videoClient.DeleteTask(ctx, input.ID)
	if err != nil {
		s.log.Error(err.Error())
		return models.DeleteVideoTaskOutput{}, err
	}
	if err := s.taskRepository.MarkHandled(ctx, input.ID, output.Status); err != nil {
		s.log.Error(err.Error())
		return output, nil
	}
	output.Recorded = true
	return output, nil
}

// persistTask 尽力保存官方任务快照，但不会用数据库故障覆盖已经取得的 MiniMax 结果。
func (s *VideoService) persistTask(ctx context.Context, task models.VideoTask) {
	if err := s.taskRepository.UpdateTask(ctx, task); err != nil {
		s.log.Error(err.Error())
	}
}

// attachArchive 把已有状态或首次自动归档结果附加到 MiniMax 任务，不改变任务成功状态。
func (s *VideoService) attachArchive(ctx context.Context, task *models.VideoTask) {
	if !s.archiveConfig.Enabled || task.Status != "succeeded" {
		return
	}
	if !s.archiveConfig.ArchiveOnSuccess {
		existing, found, err := s.taskRepository.GetArchive(ctx, task.ID)
		if err != nil {
			s.log.Error(err.Error())
			return
		}
		if found {
			task.Archive = &existing
		}
		return
	}
	archive, err := s.archiveTask(ctx, *task, false)
	if archive.Status != "" {
		task.Archive = &archive
	}
	if err != nil {
		s.log.Error(err.Error())
	}
}

// archiveTask 执行自动或显式归档；自动模式复用已有成功或失败状态，避免重复尝试。
func (s *VideoService) archiveTask(
	ctx context.Context,
	task models.VideoTask,
	force bool,
) (models.VideoArchive, error) {
	if task.Status != "succeeded" {
		return models.VideoArchive{}, errors.New("只有 succeeded 视频任务可以归档")
	}
	existing, found, err := s.taskRepository.GetArchive(ctx, task.ID)
	if err != nil {
		s.log.Error(err.Error())
	} else if found && (existing.Status == "succeeded" || !force) {
		return existing, nil
	}
	if strings.TrimSpace(task.Content.URL) == "" {
		return models.VideoArchive{}, errors.New("成功任务缺少 content.url，无法归档")
	}

	now := time.Now().UTC()
	tosURL, archiveErr := s.archiveClient.Archive(ctx, task.ID, task.Content.URL)
	archive := models.VideoArchive{AttemptedAt: &now}
	if archiveErr != nil {
		archive.Status = "failed"
		archive.Error = archiveErr.Error()
	} else {
		archive.Status = "succeeded"
		archive.TOSURL = tosURL
		archive.ArchivedAt = &now
	}
	recorded, recordErr := s.taskRepository.UpdateArchive(ctx, task.ID, archive)
	if recordErr != nil {
		s.log.Error(recordErr.Error())
	} else {
		archive.Recorded = recorded
	}
	if archiveErr != nil {
		return archive, archiveErr
	}
	return archive, nil
}

// isTerminalStatus 判断 MiniMax 任务是否已进入无需继续轮询的终态。
func isTerminalStatus(status string) bool {
	switch status {
	case "succeeded", "failed", "cancelled":
		return true
	default:
		return false
	}
}

// issuesError 将结构化预检问题转换为 MCP 工具的简洁错误信息。
func issuesError(prefix string, issues []models.ValidationIssue) error {
	var message strings.Builder
	message.WriteString(prefix)
	for _, issue := range issues {
		message.WriteString("; ")
		message.WriteString(issue.Field)
		message.WriteString(" [")
		message.WriteString(issue.Code)
		message.WriteString("]: ")
		message.WriteString(issue.Message)
	}
	return errors.New(message.String())
}
