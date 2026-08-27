package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"time"

	"mcp-minimax-h3/internal/client"
	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
	"mcp-minimax-h3/internal/repository"
)

// VideoUpscaleService 负责 LAS 视频超分预检、创建和有限时间轮询。
type VideoUpscaleService struct {
	// las 保存固定输出目录和 LAS 能力边界。
	las config.LASConfig
	// polling 保存等待工具的默认值与最长占用边界。
	polling config.PollingConfig
	// upscaleClient 是唯一允许访问 LAS Submit/Poll 接口的依赖。
	upscaleClient client.UpscaleClient
	// upscaleRepository 保存 LAS 任务创建和后续 Poll 快照。
	upscaleRepository repository.UpscaleTaskRepository
	// log 记录错误产生位置，业务错误始终原样返回。
	log *slog.Logger
}

// NewVideoUpscaleService 创建 LAS 视频超分业务服务。
func NewVideoUpscaleService(
	las config.LASConfig,
	polling config.PollingConfig,
	upscaleClient client.UpscaleClient,
	upscaleRepository repository.UpscaleTaskRepository,
	logger *slog.Logger,
) *VideoUpscaleService {
	if upscaleClient == nil {
		panic("service: UpscaleClient 不能为空")
	}
	if upscaleRepository == nil {
		panic("service: UpscaleTaskRepository 不能为空")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &VideoUpscaleService{
		las:               las,
		polling:           polling,
		upscaleClient:     upscaleClient,
		upscaleRepository: upscaleRepository,
		log:               logger,
	}
}

// ValidateVideoUpscaleTask 在本地预检视频地址、清晰度和服务端输出目录。
func (s *VideoUpscaleService) ValidateVideoUpscaleTask(
	_ context.Context,
	input models.VideoUpscaleTaskInput,
) (models.ValidateVideoUpscaleTaskOutput, error) {
	return validateVideoUpscaleInput(input, s.las.OutputTOSPath), nil
}

// CreateVideoUpscaleTask 先执行相同预检，再提交可能计费的 LAS 超分任务。
func (s *VideoUpscaleService) CreateVideoUpscaleTask(
	ctx context.Context,
	input models.VideoUpscaleTaskInput,
) (models.CreateVideoUpscaleTaskOutput, error) {
	validation := validateVideoUpscaleInput(input, s.las.OutputTOSPath)
	if !validation.Valid {
		err := issuesError("视频超分请求预检失败", validation.Issues)
		s.log.Error(err.Error())
		return models.CreateVideoUpscaleTaskOutput{}, err
	}
	outputBasename, err := newUpscaleOutputBasename()
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateVideoUpscaleTaskOutput{}, err
	}
	submitInput := models.VideoUpscaleSubmitInput{
		VideoUpscaleTaskInput: models.VideoUpscaleTaskInput{
			VideoURL:   strings.TrimSpace(input.VideoURL),
			Resolution: strings.TrimSpace(input.Resolution),
		},
		TargetWidth:    validation.TargetWidth,
		TargetHeight:   validation.TargetHeight,
		OutputTOSPath:  validation.OutputTOSPath,
		OutputBasename: outputBasename,
	}
	output, err := s.upscaleClient.Submit(ctx, submitInput)
	if err != nil {
		s.log.Error(err.Error())
		return models.CreateVideoUpscaleTaskOutput{}, err
	}
	if err = s.upscaleRepository.Create(ctx, submitInput, output); err != nil {
		s.log.Error(err.Error())
		return output, nil
	}
	output.Recorded = true
	return output, nil
}

// WaitVideoUpscaleTask 在服务端配置的时间边界内轮询 LAS Poll 接口。
//
// 方法不会创建后台任务；达到本次等待上限时返回最后快照并标记 timed_out。
func (s *VideoUpscaleService) WaitVideoUpscaleTask(
	ctx context.Context,
	input models.WaitVideoUpscaleTaskInput,
) (models.WaitVideoUpscaleTaskOutput, error) {
	if strings.TrimSpace(input.TaskID) == "" {
		err := errors.New("task_id 不能为空")
		s.log.Error(err.Error())
		return models.WaitVideoUpscaleTaskOutput{}, err
	}
	timeoutSeconds := input.TimeoutSeconds
	if timeoutSeconds == 0 {
		timeoutSeconds = s.polling.DefaultWaitSeconds
	}
	if timeoutSeconds < 1 || timeoutSeconds > s.polling.MaxWaitSeconds {
		err := errors.New("timeout_seconds 必须在 1 到服务端 polling.max_wait_seconds 之间")
		s.log.Error(err.Error())
		return models.WaitVideoUpscaleTaskOutput{}, err
	}
	intervalSeconds := input.PollIntervalSeconds
	if intervalSeconds == 0 {
		intervalSeconds = s.polling.IntervalSeconds
	}
	if intervalSeconds < 1 || intervalSeconds > s.polling.MaxWaitSeconds {
		err := errors.New("poll_interval_seconds 必须在 1 到服务端 polling.max_wait_seconds 之间")
		s.log.Error(err.Error())
		return models.WaitVideoUpscaleTaskOutput{}, err
	}

	waitContext, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	task, err := s.upscaleClient.Poll(waitContext, strings.TrimSpace(input.TaskID))
	if err != nil {
		s.log.Error(err.Error())
		return models.WaitVideoUpscaleTaskOutput{}, err
	}
	s.persistUpscaleTask(waitContext, task)
	if isUpscaleTerminalStatus(task.TaskStatus) {
		return models.WaitVideoUpscaleTaskOutput{VideoUpscaleTask: task}, nil
	}

	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			s.log.Error(err.Error())
			return models.WaitVideoUpscaleTaskOutput{}, err
		case <-waitContext.Done():
			if ctx.Err() != nil {
				err = ctx.Err()
				s.log.Error(err.Error())
				return models.WaitVideoUpscaleTaskOutput{}, err
			}
			return models.WaitVideoUpscaleTaskOutput{VideoUpscaleTask: task, TimedOut: true}, nil
		case <-ticker.C:
			nextTask, pollErr := s.upscaleClient.Poll(waitContext, strings.TrimSpace(input.TaskID))
			if pollErr != nil {
				if errors.Is(pollErr, context.DeadlineExceeded) && waitContext.Err() != nil && ctx.Err() == nil {
					return models.WaitVideoUpscaleTaskOutput{VideoUpscaleTask: task, TimedOut: true}, nil
				}
				s.log.Error(pollErr.Error())
				return models.WaitVideoUpscaleTaskOutput{}, pollErr
			}
			task = nextTask
			s.persistUpscaleTask(waitContext, task)
			if isUpscaleTerminalStatus(task.TaskStatus) {
				return models.WaitVideoUpscaleTaskOutput{VideoUpscaleTask: task}, nil
			}
		}
	}
}

// persistUpscaleTask 尽力保存 LAS 快照，但不会用数据库故障覆盖供应商结果。
func (s *VideoUpscaleService) persistUpscaleTask(ctx context.Context, task models.VideoUpscaleTask) {
	if err := s.upscaleRepository.UpdateTask(ctx, task); err != nil {
		s.log.Error(err.Error())
	}
}

// isUpscaleTerminalStatus 判断 LAS 任务是否已进入无需继续轮询的终态。
func isUpscaleTerminalStatus(status string) bool {
	switch status {
	case "COMPLETED", "FAILED", "TIMEOUT":
		return true
	default:
		return false
	}
}

// newUpscaleOutputBasename 生成不含输入文件信息的随机结果文件名基底。
func newUpscaleOutputBasename() (string, error) {
	randomBytes := make([]byte, 12)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return "upscale-" + hex.EncodeToString(randomBytes), nil
}
