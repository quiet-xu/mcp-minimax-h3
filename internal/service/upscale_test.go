package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/models"
)

// fakeUpscaleClient 为 Service 测试隔离真实 LAS 网络请求。
type fakeUpscaleClient struct {
	submitOutput models.CreateVideoUpscaleTaskOutput
	submitError  error
	submitInput  models.VideoUpscaleSubmitInput
	submitCalls  int
	pollTasks    []models.VideoUpscaleTask
	pollError    error
	pollCalls    int
	// blockPollAfterFirst 表示第二次 Poll 起等待上下文结束，用于稳定复现轮询中的本地超时。
	blockPollAfterFirst bool
}

// Submit 记录已预检的提交参数并返回测试结果。
func (f *fakeUpscaleClient) Submit(
	_ context.Context,
	input models.VideoUpscaleSubmitInput,
) (models.CreateVideoUpscaleTaskOutput, error) {
	f.submitCalls++
	f.submitInput = input
	return f.submitOutput, f.submitError
}

// Poll 按顺序返回测试任务快照，耗尽后重复最后一个快照。
func (f *fakeUpscaleClient) Poll(
	ctx context.Context,
	_ string,
) (models.VideoUpscaleTask, error) {
	f.pollCalls++
	if err := ctx.Err(); err != nil {
		return models.VideoUpscaleTask{}, err
	}
	if f.blockPollAfterFirst && f.pollCalls > 1 {
		<-ctx.Done()
		return models.VideoUpscaleTask{}, ctx.Err()
	}
	if f.pollError != nil {
		return models.VideoUpscaleTask{}, f.pollError
	}
	if len(f.pollTasks) == 0 {
		return models.VideoUpscaleTask{}, nil
	}
	index := f.pollCalls - 1
	if index >= len(f.pollTasks) {
		index = len(f.pollTasks) - 1
	}
	return f.pollTasks[index], nil
}

// fakeUpscaleTaskRepository 为 Service 测试记录持久化调用。
type fakeUpscaleTaskRepository struct {
	createCalls int
	updateCalls int
	createError error
	updateError error
}

// Create 记录任务创建持久化调用。
func (f *fakeUpscaleTaskRepository) Create(
	context.Context,
	models.VideoUpscaleSubmitInput,
	models.CreateVideoUpscaleTaskOutput,
) error {
	f.createCalls++
	return f.createError
}

// UpdateTask 记录 Poll 快照持久化调用。
func (f *fakeUpscaleTaskRepository) UpdateTask(context.Context, models.VideoUpscaleTask) error {
	f.updateCalls++
	return f.updateError
}

// TestVideoUpscaleServiceRejectsInvalidCreate 验证预检失败时不会请求 LAS 或写数据库。
func TestVideoUpscaleServiceRejectsInvalidCreate(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{}
	repository := &fakeUpscaleTaskRepository{}
	upscaleService := newTestVideoUpscaleService(upscaleClient, repository)

	_, err := upscaleService.CreateVideoUpscaleTask(context.Background(), models.VideoUpscaleTaskInput{
		VideoURL:   "file:///tmp/input.mp4",
		Resolution: "720p",
	})
	if err == nil {
		t.Fatal("CreateVideoUpscaleTask() error = nil")
	}
	if upscaleClient.submitCalls != 0 || repository.createCalls != 0 {
		t.Fatalf("calls = submit %d, create %d", upscaleClient.submitCalls, repository.createCalls)
	}
}

// TestVideoUpscaleServiceCreatesAndRecordsTask 验证合法请求生成唯一文件名并写入任务记录。
func TestVideoUpscaleServiceCreatesAndRecordsTask(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{submitOutput: models.CreateVideoUpscaleTaskOutput{
		TaskID:       "task-123",
		TaskStatus:   "PENDING",
		BusinessCode: "0",
	}}
	repository := &fakeUpscaleTaskRepository{}
	upscaleService := newTestVideoUpscaleService(upscaleClient, repository)

	output, err := upscaleService.CreateVideoUpscaleTask(context.Background(), models.VideoUpscaleTaskInput{
		VideoURL:   "https://example.com/input.mp4",
		Resolution: "4k",
	})
	if err != nil {
		t.Fatalf("CreateVideoUpscaleTask() error = %v", err)
	}
	if output.TaskID != "task-123" || !output.Recorded || repository.createCalls != 1 {
		t.Fatalf("output = %#v, createCalls = %d", output, repository.createCalls)
	}
	if upscaleClient.submitInput.TargetWidth != 3840 ||
		upscaleClient.submitInput.TargetHeight != 2160 ||
		upscaleClient.submitInput.OutputTOSPath != "tos://bucket/results/" ||
		len(upscaleClient.submitInput.OutputBasename) <= len("upscale-") {
		t.Fatalf("submit input = %#v", upscaleClient.submitInput)
	}
}

// TestVideoUpscaleServiceReturnsSupplierSuccessWhenRecordingFails 验证数据库故障不会隐藏已创建的计费任务。
func TestVideoUpscaleServiceReturnsSupplierSuccessWhenRecordingFails(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{submitOutput: models.CreateVideoUpscaleTaskOutput{
		TaskID: "task-123", TaskStatus: "PENDING", BusinessCode: "0",
	}}
	repository := &fakeUpscaleTaskRepository{createError: errors.New("database unavailable")}
	upscaleService := newTestVideoUpscaleService(upscaleClient, repository)

	output, err := upscaleService.CreateVideoUpscaleTask(context.Background(), models.VideoUpscaleTaskInput{
		VideoURL: "https://example.com/input.mp4", Resolution: "1080p",
	})
	if err != nil {
		t.Fatalf("CreateVideoUpscaleTask() error = %v", err)
	}
	if output.TaskID != "task-123" || output.Recorded {
		t.Fatalf("output = %#v", output)
	}
}

// TestVideoUpscaleServiceWaitsUntilCompleted 验证等待工具先立即查询，再轮询到 LAS 终态。
func TestVideoUpscaleServiceWaitsUntilCompleted(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{pollTasks: []models.VideoUpscaleTask{
		{TaskID: "task-123", TaskStatus: "PENDING", BusinessCode: "0"},
		{TaskID: "task-123", TaskStatus: "COMPLETED", BusinessCode: "0", OutputVideoURL: "https://example.com/output.mp4"},
	}}
	repository := &fakeUpscaleTaskRepository{}
	upscaleService := newTestVideoUpscaleService(upscaleClient, repository)

	output, err := upscaleService.WaitVideoUpscaleTask(context.Background(), models.WaitVideoUpscaleTaskInput{
		TaskID: "task-123", TimeoutSeconds: 2, PollIntervalSeconds: 1,
	})
	if err != nil {
		t.Fatalf("WaitVideoUpscaleTask() error = %v", err)
	}
	if output.TaskStatus != "COMPLETED" || output.TimedOut || upscaleClient.pollCalls != 2 || repository.updateCalls != 2 {
		t.Fatalf("output = %#v, pollCalls = %d, updateCalls = %d", output, upscaleClient.pollCalls, repository.updateCalls)
	}
}

// TestVideoUpscaleServiceReturnsLocalWaitTimeout 验证本次 MCP 超时不会被伪装成 LAS 任务失败。
func TestVideoUpscaleServiceReturnsLocalWaitTimeout(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{pollTasks: []models.VideoUpscaleTask{
		{TaskID: "task-123", TaskStatus: "RUNNING", BusinessCode: "0"},
	}}
	upscaleService := newTestVideoUpscaleService(upscaleClient, &fakeUpscaleTaskRepository{})

	output, err := upscaleService.WaitVideoUpscaleTask(context.Background(), models.WaitVideoUpscaleTaskInput{
		TaskID: "task-123", TimeoutSeconds: 1, PollIntervalSeconds: 1,
	})
	if err != nil {
		t.Fatalf("WaitVideoUpscaleTask() error = %v", err)
	}
	if !output.TimedOut || output.TaskStatus != "RUNNING" {
		t.Fatalf("output = %#v", output)
	}
}

// TestVideoUpscaleServiceTreatsPollDeadlineAsLocalWaitTimeout 验证轮询请求跨过本地截止时间时仍返回最后快照。
func TestVideoUpscaleServiceTreatsPollDeadlineAsLocalWaitTimeout(t *testing.T) {
	upscaleClient := &fakeUpscaleClient{
		pollTasks: []models.VideoUpscaleTask{{
			TaskID: "task-123", TaskStatus: "RUNNING", BusinessCode: "0",
		}},
		blockPollAfterFirst: true,
	}
	upscaleService := newTestVideoUpscaleService(upscaleClient, &fakeUpscaleTaskRepository{})

	output, err := upscaleService.WaitVideoUpscaleTask(context.Background(), models.WaitVideoUpscaleTaskInput{
		TaskID: "task-123", TimeoutSeconds: 2, PollIntervalSeconds: 1,
	})
	if err != nil {
		t.Fatalf("WaitVideoUpscaleTask() error = %v", err)
	}
	if !output.TimedOut || output.TaskStatus != "RUNNING" || upscaleClient.pollCalls != 2 {
		t.Fatalf("output = %#v, pollCalls = %d", output, upscaleClient.pollCalls)
	}
}

// TestVideoUpscaleServiceReturnsTerminalFailureSnapshot 验证 LAS FAILED 和 TIMEOUT 作为可诊断终态返回。
func TestVideoUpscaleServiceReturnsTerminalFailureSnapshot(t *testing.T) {
	for _, status := range []string{"FAILED", "TIMEOUT"} {
		t.Run(status, func(t *testing.T) {
			upscaleService := newTestVideoUpscaleService(
				&fakeUpscaleClient{pollTasks: []models.VideoUpscaleTask{{TaskID: "task-123", TaskStatus: status, ErrorMessage: "failed"}}},
				&fakeUpscaleTaskRepository{},
			)
			output, err := upscaleService.WaitVideoUpscaleTask(context.Background(), models.WaitVideoUpscaleTaskInput{TaskID: "task-123"})
			if err != nil {
				t.Fatalf("WaitVideoUpscaleTask() error = %v", err)
			}
			if output.TaskStatus != status || output.TimedOut {
				t.Fatalf("output = %#v", output)
			}
		})
	}
}

// newTestVideoUpscaleService 创建使用短轮询边界和丢弃日志的测试 Service。
func newTestVideoUpscaleService(
	upscaleClient *fakeUpscaleClient,
	repository *fakeUpscaleTaskRepository,
) *VideoUpscaleService {
	return NewVideoUpscaleService(
		config.LASConfig{
			Enabled: true, APIKey: "test", BaseURL: "https://las.example.com/api/v1",
			OutputTOSPath: "tos://bucket/results/", TimeoutSeconds: 5,
		},
		config.PollingConfig{IntervalSeconds: 1, DefaultWaitSeconds: 1, MaxWaitSeconds: 3},
		upscaleClient,
		repository,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
}
