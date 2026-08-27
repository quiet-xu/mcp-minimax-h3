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

// fakeVideoClient 是业务服务测试使用的可观察视频 Client。
type fakeVideoClient struct {
	// createCalls 记录创建方法调用次数。
	createCalls int
	// getCalls 记录查询方法调用次数。
	getCalls int
	// deleteCalls 记录删除方法调用次数。
	deleteCalls int
	// tasks 保存每次查询依次返回的任务快照。
	tasks []models.VideoTask
	// err 是各方法需要返回的固定错误。
	err error
}

// fakeTaskRepository 是业务服务测试使用的任务记录仓储。
type fakeTaskRepository struct {
	// createCalls 记录创建任务记录次数。
	createCalls int
	// updateCalls 记录单任务状态刷新次数。
	updateCalls int
	// updateManyCalls 记录任务列表刷新次数。
	updateManyCalls int
	// deleteCalls 记录删除状态写入次数。
	deleteCalls int
	// getArchiveCalls 记录归档状态读取次数。
	getArchiveCalls int
	// updateArchiveCalls 记录归档状态写入次数。
	updateArchiveCalls int
	// archive 保存归档状态读取时返回的数据。
	archive models.VideoArchive
	// archiveFound 表示归档状态读取是否命中记录。
	archiveFound bool
	// archiveRecorded 表示归档状态更新是否命中已有任务记录。
	archiveRecorded bool
	// err 是各仓储方法需要返回的固定错误。
	err error
}

// fakeVideoArchiveClient 是业务服务测试使用的可观察归档 Client。
type fakeVideoArchiveClient struct {
	// calls 记录归档调用次数。
	calls int
	// tosURL 是归档成功时返回的固定永久地址。
	tosURL string
	// err 是归档需要返回的固定错误。
	err error
}

// Create 记录任务创建持久化调用。
func (f *fakeTaskRepository) Create(
	_ context.Context,
	_ models.CreateVideoTaskInput,
	_ models.CreateVideoTaskOutput,
) error {
	f.createCalls++
	return f.err
}

// UpdateTask 记录单任务状态刷新调用。
func (f *fakeTaskRepository) UpdateTask(_ context.Context, _ models.VideoTask) error {
	f.updateCalls++
	return f.err
}

// UpdateTasks 记录任务列表刷新调用。
func (f *fakeTaskRepository) UpdateTasks(_ context.Context, _ []models.VideoTask) error {
	f.updateManyCalls++
	return f.err
}

// MarkHandled 记录任务删除状态写入调用。
func (f *fakeTaskRepository) MarkHandled(_ context.Context, _ string, _ string) error {
	f.deleteCalls++
	return f.err
}

// GetArchive 返回预设归档状态。
func (f *fakeTaskRepository) GetArchive(
	_ context.Context,
	_ string,
) (models.VideoArchive, bool, error) {
	f.getArchiveCalls++
	if f.err != nil {
		return models.VideoArchive{}, false, f.err
	}
	return f.archive, f.archiveFound, nil
}

// UpdateArchive 记录归档状态写入并返回预设持久化结果。
func (f *fakeTaskRepository) UpdateArchive(
	_ context.Context,
	_ string,
	archive models.VideoArchive,
) (bool, error) {
	f.updateArchiveCalls++
	f.archive = archive
	if f.err != nil {
		return false, f.err
	}
	return f.archiveRecorded, nil
}

// Archive 返回预设永久地址或错误。
func (f *fakeVideoArchiveClient) Archive(
	_ context.Context,
	_ string,
	_ string,
) (string, error) {
	f.calls++
	return f.tosURL, f.err
}

// CreateTask 记录调用并返回固定任务标识。
func (f *fakeVideoClient) CreateTask(
	_ context.Context,
	_ models.CreateVideoTaskInput,
) (models.CreateVideoTaskOutput, error) {
	f.createCalls++
	if f.err != nil {
		return models.CreateVideoTaskOutput{}, f.err
	}
	return models.CreateVideoTaskOutput{ID: "task-created"}, nil
}

// GetTask 按顺序返回预设任务快照。
func (f *fakeVideoClient) GetTask(_ context.Context, _ string) (models.VideoTask, error) {
	f.getCalls++
	if f.err != nil {
		return models.VideoTask{}, f.err
	}
	if len(f.tasks) == 0 {
		return models.VideoTask{ID: "task-id", Status: "running"}, nil
	}
	index := f.getCalls - 1
	if index >= len(f.tasks) {
		index = len(f.tasks) - 1
	}
	return f.tasks[index], nil
}

// ListTasks 返回空任务列表或预设错误。
func (f *fakeVideoClient) ListTasks(
	_ context.Context,
	_ models.ListVideoTasksInput,
) (models.ListVideoTasksOutput, error) {
	if f.err != nil {
		return models.ListVideoTasksOutput{}, f.err
	}
	return models.ListVideoTasksOutput{Items: []models.VideoTask{}}, nil
}

// DeleteTask 记录调用并返回预设错误。
func (f *fakeVideoClient) DeleteTask(_ context.Context, taskID string) (models.DeleteVideoTaskOutput, error) {
	f.deleteCalls++
	if f.err != nil {
		return models.DeleteVideoTaskOutput{}, f.err
	}
	return models.DeleteVideoTaskOutput{ID: taskID, Action: "deleted", Status: "deleted"}, nil
}

// TestCreateVideoTaskPreflightsBeforeClient 验证非法请求不会到达可能计费的创建接口。
func TestCreateVideoTaskPreflightsBeforeClient(t *testing.T) {
	testCases := []models.CreateVideoTaskInput{
		{},
		{
			Model:   "MiniMax-H2",
			Content: []models.ContentItem{textItem("生成视频")},
		},
	}
	for _, input := range testCases {
		fake := &fakeVideoClient{}
		service := newTestVideoService(fake)
		_, err := service.CreateVideoTask(context.Background(), input)
		if err == nil {
			t.Fatal("CreateVideoTask() error = nil, want validation error")
		}
		if fake.createCalls != 0 {
			t.Fatalf("createCalls = %d, want 0", fake.createCalls)
		}
	}
}

// TestCreateVideoTaskForwardsValidInput 验证合法请求只调用一次创建接口。
func TestCreateVideoTaskForwardsValidInput(t *testing.T) {
	fake := &fakeVideoClient{}
	taskRepository := &fakeTaskRepository{}
	service := newTestVideoServiceWithRepository(fake, taskRepository)
	output, err := service.CreateVideoTask(context.Background(), validVideoCreateInput())
	if err != nil {
		t.Fatalf("CreateVideoTask() error = %v", err)
	}
	if output.ID != "task-created" || !output.Recorded || fake.createCalls != 1 ||
		taskRepository.createCalls != 1 {
		t.Fatalf("output = %#v, createCalls = %d", output, fake.createCalls)
	}
}

// TestCreateVideoTaskReturnsProviderIDWhenRecordingFails 验证数据库失败不会诱导 Agent 重试已成功创建的计费任务。
func TestCreateVideoTaskReturnsProviderIDWhenRecordingFails(t *testing.T) {
	fake := &fakeVideoClient{}
	taskRepository := &fakeTaskRepository{err: errors.New("postgres unavailable")}
	service := newTestVideoServiceWithRepository(fake, taskRepository)
	output, err := service.CreateVideoTask(context.Background(), validVideoCreateInput())
	if err != nil {
		t.Fatalf("CreateVideoTask() error = %v, want provider success", err)
	}
	if output.ID != "task-created" || output.Recorded || fake.createCalls != 1 {
		t.Fatalf("output = %#v, createCalls = %d", output, fake.createCalls)
	}
}

// TestWaitVideoTaskReturnsTerminalTaskImmediately 验证终态任务不会继续轮询。
func TestWaitVideoTaskReturnsTerminalTaskImmediately(t *testing.T) {
	fake := &fakeVideoClient{
		tasks: []models.VideoTask{{ID: "task-id", Status: "succeeded"}},
	}
	service := newTestVideoService(fake)
	output, err := service.WaitVideoTask(context.Background(), models.WaitVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("WaitVideoTask() error = %v", err)
	}
	if output.Status != "succeeded" || output.TimedOut || fake.getCalls != 1 {
		t.Fatalf("output = %#v, getCalls = %d", output, fake.getCalls)
	}
}

// TestGetVideoTaskArchivesFirstSuccessfulSnapshot 验证首次查询成功任务时自动归档并附带永久地址。
func TestGetVideoTaskArchivesFirstSuccessfulSnapshot(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{
		ID:      "task-id",
		Status:  "succeeded",
		Content: models.VideoTaskContent{URL: "https://example.com/video.mp4"},
	}}}
	taskRepository := &fakeTaskRepository{archiveRecorded: true}
	archiveClient := &fakeVideoArchiveClient{tosURL: "tos://bucket/archive/task-id.mp4"}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("GetVideoTask() error = %v", err)
	}
	if output.Status != "succeeded" ||
		output.Archive == nil ||
		output.Archive.Status != "succeeded" ||
		output.Archive.TOSURL != "tos://bucket/archive/task-id.mp4" ||
		!output.Archive.Recorded ||
		archiveClient.calls != 1 ||
		taskRepository.updateArchiveCalls != 1 {
		t.Fatalf("output = %#v, archive calls = %d, repository = %#v", output, archiveClient.calls, taskRepository)
	}
}

// TestGetVideoTaskKeepsProviderSuccessWhenArchiveFails 验证自动归档失败不会覆盖MiniMax成功状态。
func TestGetVideoTaskKeepsProviderSuccessWhenArchiveFails(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{
		ID:      "task-id",
		Status:  "succeeded",
		Content: models.VideoTaskContent{URL: "https://example.com/video.mp4"},
	}}}
	taskRepository := &fakeTaskRepository{archiveRecorded: true}
	archiveClient := &fakeVideoArchiveClient{err: errors.New("download expired")}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("GetVideoTask() error = %v, want provider success", err)
	}
	if output.Status != "succeeded" ||
		output.Archive == nil ||
		output.Archive.Status != "failed" ||
		output.Archive.Error != "download expired" ||
		!output.Archive.Recorded {
		t.Fatalf("output = %#v", output)
	}
}

// TestGetVideoTaskDoesNotAutomaticallyRetryFailedArchive 验证已有失败状态只附加返回，不在每次查询时重复下载。
func TestGetVideoTaskDoesNotAutomaticallyRetryFailedArchive(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{
		ID:      "task-id",
		Status:  "succeeded",
		Content: models.VideoTaskContent{URL: "https://example.com/video.mp4"},
	}}}
	taskRepository := &fakeTaskRepository{
		archive:      models.VideoArchive{Status: "failed", Error: "expired", Recorded: true},
		archiveFound: true,
	}
	archiveClient := &fakeVideoArchiveClient{tosURL: "tos://bucket/archive/task-id.mp4"}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("GetVideoTask() error = %v", err)
	}
	if output.Archive == nil || output.Archive.Status != "failed" || archiveClient.calls != 0 {
		t.Fatalf("output = %#v, archive calls = %d", output, archiveClient.calls)
	}
}

// TestGetVideoTaskReturnsExistingArchiveWithoutTemporaryURL 验证永久归档存在后不再依赖MiniMax临时地址。
func TestGetVideoTaskReturnsExistingArchiveWithoutTemporaryURL(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{ID: "task-id", Status: "succeeded"}}}
	taskRepository := &fakeTaskRepository{
		archive: models.VideoArchive{
			Status:   "succeeded",
			TOSURL:   "tos://bucket/archive/task-id.mp4",
			Recorded: true,
		},
		archiveFound: true,
	}
	archiveClient := &fakeVideoArchiveClient{}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("GetVideoTask() error = %v", err)
	}
	if output.Archive == nil || output.Archive.TOSURL == "" || archiveClient.calls != 0 {
		t.Fatalf("output = %#v, archive calls = %d", output, archiveClient.calls)
	}
}

// TestGetVideoTaskReturnsExistingArchiveWhenAutomaticArchiveDisabled 验证关闭自动归档后仍会返回显式归档留下的永久地址。
func TestGetVideoTaskReturnsExistingArchiveWhenAutomaticArchiveDisabled(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{ID: "task-id", Status: "succeeded"}}}
	taskRepository := &fakeTaskRepository{
		archive: models.VideoArchive{
			Status:   "succeeded",
			TOSURL:   "tos://bucket/archive/task-id.mp4",
			Recorded: true,
		},
		archiveFound: true,
	}
	archiveClient := &fakeVideoArchiveClient{}
	videoService := newTestVideoServiceWithRepository(videoClient, taskRepository).
		WithVideoArchive(config.TOSArchiveConfig{Enabled: true, ArchiveOnSuccess: false}, archiveClient)
	output, err := videoService.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if err != nil {
		t.Fatalf("GetVideoTask() error = %v", err)
	}
	if output.Archive == nil ||
		output.Archive.TOSURL != "tos://bucket/archive/task-id.mp4" ||
		archiveClient.calls != 0 {
		t.Fatalf("output = %#v, archive calls = %d", output, archiveClient.calls)
	}
}

// TestArchiveVideoTaskExplicitlyRetriesFailedArchive 验证显式工具会重新查询MiniMax并幂等重试已有失败归档。
func TestArchiveVideoTaskExplicitlyRetriesFailedArchive(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{
		ID:      "task-id",
		Status:  "succeeded",
		Content: models.VideoTaskContent{URL: "https://example.com/video.mp4"},
	}}}
	taskRepository := &fakeTaskRepository{
		archive:         models.VideoArchive{Status: "failed", Error: "expired", Recorded: true},
		archiveFound:    true,
		archiveRecorded: true,
	}
	archiveClient := &fakeVideoArchiveClient{tosURL: "tos://bucket/archive/task-id.mp4"}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.ArchiveVideoTask(
		context.Background(),
		models.ArchiveVideoTaskInput{ID: "task-id"},
	)
	if err != nil {
		t.Fatalf("ArchiveVideoTask() error = %v", err)
	}
	if output.ID != "task-id" ||
		output.Status != "succeeded" ||
		output.TOSURL == "" ||
		!output.Recorded ||
		archiveClient.calls != 1 {
		t.Fatalf("output = %#v, archive calls = %d", output, archiveClient.calls)
	}
}

// TestArchiveVideoTaskRejectsUnfinishedTask 验证显式归档不会下载尚未成功的MiniMax任务。
func TestArchiveVideoTaskRejectsUnfinishedTask(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{ID: "task-id", Status: "running"}}}
	archiveClient := &fakeVideoArchiveClient{}
	videoService := newTestVideoServiceWithArchive(videoClient, &fakeTaskRepository{}, archiveClient)
	_, err := videoService.ArchiveVideoTask(
		context.Background(),
		models.ArchiveVideoTaskInput{ID: "task-id"},
	)
	if err == nil || archiveClient.calls != 0 {
		t.Fatalf("ArchiveVideoTask() error = %v, archive calls = %d", err, archiveClient.calls)
	}
}

// TestArchiveVideoTaskReturnsTOSSuccessWhenRecordingFails 验证数据库故障不会把已完成的 TOS 上传伪装成失败。
func TestArchiveVideoTaskReturnsTOSSuccessWhenRecordingFails(t *testing.T) {
	videoClient := &fakeVideoClient{tasks: []models.VideoTask{{
		ID:      "task-id",
		Status:  "succeeded",
		Content: models.VideoTaskContent{URL: "https://example.com/video.mp4"},
	}}}
	taskRepository := &fakeTaskRepository{err: errors.New("postgres unavailable")}
	archiveClient := &fakeVideoArchiveClient{tosURL: "tos://bucket/archive/task-id.mp4"}
	videoService := newTestVideoServiceWithArchive(videoClient, taskRepository, archiveClient)
	output, err := videoService.ArchiveVideoTask(
		context.Background(),
		models.ArchiveVideoTaskInput{ID: "task-id"},
	)
	if err != nil {
		t.Fatalf("ArchiveVideoTask() error = %v, want TOS success", err)
	}
	if output.Status != "succeeded" || output.TOSURL == "" || output.Recorded {
		t.Fatalf("output = %#v", output)
	}
}

// TestWaitVideoTaskReturnsLastSnapshotOnTimeout 验证等待上限不会变成后台轮询任务。
func TestWaitVideoTaskReturnsLastSnapshotOnTimeout(t *testing.T) {
	fake := &fakeVideoClient{
		tasks: []models.VideoTask{{ID: "task-id", Status: "running"}},
	}
	service := newTestVideoService(fake)
	output, err := service.WaitVideoTask(context.Background(), models.WaitVideoTaskInput{
		ID:                  "task-id",
		TimeoutSeconds:      1,
		PollIntervalSeconds: 2,
	})
	if err != nil {
		t.Fatalf("WaitVideoTask() error = %v", err)
	}
	if !output.TimedOut || output.Status != "running" || fake.getCalls != 1 {
		t.Fatalf("output = %#v, getCalls = %d", output, fake.getCalls)
	}
}

// TestServiceReturnsOriginalClientError 验证业务层不封装官方 Client 错误。
func TestServiceReturnsOriginalClientError(t *testing.T) {
	wantErr := errors.New("ark unavailable")
	service := newTestVideoService(&fakeVideoClient{err: wantErr})
	_, err := service.GetVideoTask(context.Background(), models.GetVideoTaskInput{ID: "task-id"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetVideoTask() error = %v, want original error", err)
	}
}

// TestDeleteVideoTaskRecordsOfficialDeletion 验证删除成功后同步写入本地任务记录。
func TestDeleteVideoTaskRecordsOfficialDeletion(t *testing.T) {
	fake := &fakeVideoClient{}
	taskRepository := &fakeTaskRepository{}
	service := newTestVideoServiceWithRepository(fake, taskRepository)
	output, err := service.DeleteVideoTask(
		context.Background(),
		models.DeleteVideoTaskInput{ID: "task-id"},
	)
	if err != nil {
		t.Fatalf("DeleteVideoTask() error = %v", err)
	}
	if output.Action != "deleted" ||
		output.Status != "deleted" ||
		!output.Recorded ||
		fake.deleteCalls != 1 ||
		taskRepository.deleteCalls != 1 {
		t.Fatalf(
			"output = %#v, provider delete calls = %d, repository delete calls = %d",
			output,
			fake.deleteCalls,
			taskRepository.deleteCalls,
		)
	}
}

// validVideoCreateInput 返回业务服务测试使用的合法文生视频请求。
func validVideoCreateInput() models.CreateVideoTaskInput {
	ratio := "16:9"
	return models.CreateVideoTaskInput{
		Model: models.MiniMaxH3ModelID, Content: []models.ContentItem{textItem("生成视频")},
		Resolution: "2K", Duration: 5, Ratio: &ratio,
	}
}

// newTestVideoService 创建丢弃日志的业务服务。
func newTestVideoService(fake *fakeVideoClient) *VideoService {
	return newTestVideoServiceWithRepository(fake, &fakeTaskRepository{})
}

// newTestVideoServiceWithRepository 创建使用指定 Fake 仓储的业务服务。
func newTestVideoServiceWithRepository(
	fake *fakeVideoClient,
	taskRepository *fakeTaskRepository,
) *VideoService {
	polling := config.PollingConfig{
		IntervalSeconds:    1,
		DefaultWaitSeconds: 1,
		MaxWaitSeconds:     2,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewVideoService(polling, fake, taskRepository, logger)
}

// newTestVideoServiceWithArchive 创建启用自动归档的业务服务。
func newTestVideoServiceWithArchive(
	videoClient *fakeVideoClient,
	taskRepository *fakeTaskRepository,
	archiveClient *fakeVideoArchiveClient,
) *VideoService {
	videoService := newTestVideoServiceWithRepository(videoClient, taskRepository)
	return videoService.WithVideoArchive(config.TOSArchiveConfig{
		Enabled:          true,
		ArchiveOnSuccess: true,
	}, archiveClient)
}
