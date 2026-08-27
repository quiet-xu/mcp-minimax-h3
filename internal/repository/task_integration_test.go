package repository_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"mcp-minimax-h3/internal/config"
	"mcp-minimax-h3/internal/database"
	"mcp-minimax-h3/internal/models"
	"mcp-minimax-h3/internal/repository"
)

// TestXORMTaskRepositoryIntegration 验证真实 PostgreSQL 上的创建、刷新和删除标记。
func TestXORMTaskRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN 未设置，跳过 PostgreSQL 集成测试")
	}
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	engine, err := database.OpenPostgres(ctx, config.DatabaseConfig{
		DSNOverride:            dsn,
		MaxOpenConns:           2,
		MaxIdleConns:           1,
		ConnMaxLifetimeSeconds: 60,
		ConnectTimeoutSeconds:  10,
		AutoMigrate:            true,
		StoreRequestPayload:    true,
	}, logger)
	if err != nil {
		t.Fatalf("OpenPostgres() error = %v", err)
	}
	defer func() {
		if err := engine.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	}()

	taskID := fmt.Sprintf("integration-%d", time.Now().UnixNano())
	defer func() {
		if _, err := engine.Where("task_id = ?", taskID).
			Delete(new(models.VideoTaskRecord)); err != nil {
			t.Errorf("cleanup Delete() error = %v", err)
		}
	}()

	taskRepository := repository.NewXORMTaskRepository(engine, true, logger)
	prompt := "PostgreSQL integration test"
	aigcWatermark := true
	ratio := "16:9"
	input := models.CreateVideoTaskInput{
		Model:         models.MiniMaxH3ModelID,
		Resolution:    "2K",
		Duration:      5,
		Ratio:         &ratio,
		AIGCWatermark: &aigcWatermark,
		Content: []models.ContentItem{
			{Type: "text", Text: &prompt},
		},
	}
	if err := taskRepository.Create(
		ctx,
		input,
		models.CreateVideoTaskOutput{ID: taskID},
	); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var record models.VideoTaskRecord
	found, err := engine.Where("task_id = ?", taskID).Get(&record)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !found ||
		record.Status != "submitted" ||
		record.AIGCWatermark == nil ||
		!*record.AIGCWatermark ||
		!strings.Contains(record.RequestPayload, prompt) {
		t.Fatalf("created record = %#v", record)
	}

	task := models.VideoTask{
		ID:        taskID,
		Model:     input.Model,
		Status:    "succeeded",
		Content:   models.VideoTaskContent{URL: "https://example.com/result.mp4"},
		Usage:     models.VideoTaskUsage{CompletionTokens: 12, TotalTokens: 12},
		CreatedAt: 100,
		UpdatedAt: 200,
	}
	if err := taskRepository.UpdateTask(ctx, task); err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
	}
	archivedAt := time.Now().UTC().Truncate(time.Microsecond)
	recorded, err := taskRepository.UpdateArchive(ctx, taskID, models.VideoArchive{
		Status:      "succeeded",
		TOSURL:      "tos://archive-bucket/minimax-h3/archive/" + taskID + ".mp4",
		AttemptedAt: &archivedAt,
		ArchivedAt:  &archivedAt,
	})
	if err != nil {
		t.Fatalf("UpdateArchive() error = %v", err)
	}
	if !recorded {
		t.Fatal("UpdateArchive() recorded = false, want true")
	}
	archive, found, err := taskRepository.GetArchive(ctx, taskID)
	if err != nil {
		t.Fatalf("GetArchive() error = %v", err)
	}
	if !found || archive.Status != "succeeded" || archive.TOSURL == "" || archive.ArchivedAt == nil {
		t.Fatalf("GetArchive() archive = %#v, found = %t", archive, found)
	}
	if err := taskRepository.MarkHandled(ctx, taskID, "deleted"); err != nil {
		t.Fatalf("MarkHandled() error = %v", err)
	}

	record = models.VideoTaskRecord{}
	found, err = engine.Where("task_id = ?", taskID).Get(&record)
	if err != nil {
		t.Fatalf("Get() after update error = %v", err)
	}
	if !found ||
		record.Status != "deleted" ||
		!record.Deleted ||
		record.DeletedAt == nil ||
		record.VideoURL != task.Content.URL ||
		record.ArchiveStatus != "succeeded" ||
		record.ArchivedVideoTOSURL == "" ||
		record.TotalTokens != 12 {
		t.Fatalf("updated record = %#v", record)
	}
}
