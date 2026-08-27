package repository

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"xorm.io/xorm"
	"xorm.io/xorm/core"
	xormlog "xorm.io/xorm/log"

	"mcp-minimax-h3/internal/models"
)

// TestXORMTaskRepositoryExecutesPostgresWrites 验证仓储通过 XORM 生成 PostgreSQL 写入语句。
func TestXORMTaskRepositoryExecutesPostgresWrites(t *testing.T) {
	sqlDatabase, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	engine, err := xorm.NewEngineWithDB(
		"pgx",
		"postgres://minimax_h3:test@127.0.0.1:5432/minimax_h3_test?sslmode=disable",
		core.FromDB(sqlDatabase),
	)
	if err != nil {
		t.Fatalf("NewEngineWithDB() error = %v", err)
	}
	engine.SetLogger(xormlog.DiscardLogger{})
	engineClosed := false
	defer func() {
		if !engineClosed {
			_ = engine.Close()
		}
	}()

	taskRepository := NewXORMTaskRepository(
		engine,
		true,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	mock.ExpectQuery(`INSERT INTO "minimax_h3_video_task_records"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	prompt := "record this request"
	if err := taskRepository.Create(
		context.Background(),
		models.CreateVideoTaskInput{
			Model: "MiniMax-H2",
			Content: []models.ContentItem{
				{Type: "text", Text: &prompt},
			},
		},
		models.CreateVideoTaskOutput{ID: "task-id"},
	); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	mock.ExpectExec(`UPDATE "minimax_h3_video_task_records"`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := taskRepository.UpdateTask(context.Background(), models.VideoTask{
		ID:     "task-id",
		Model:  "MiniMax-H2",
		Status: "running",
	}); err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
	}

	mock.ExpectQuery(`SELECT .* FROM "minimax_h3_video_task_records"`).
		WillReturnRows(sqlmock.NewRows([]string{
			"archive_status",
			"archived_video_tos_url",
			"archive_error",
			"archive_attempted_at",
			"archived_at",
		}).AddRow("failed", "", "download expired", nil, nil))
	archive, found, err := taskRepository.GetArchive(context.Background(), "task-id")
	if err != nil {
		t.Fatalf("GetArchive() error = %v", err)
	}
	if !found || archive.Status != "failed" || archive.Error != "download expired" {
		t.Fatalf("GetArchive() archive = %#v, found = %t", archive, found)
	}

	mock.ExpectExec(`UPDATE "minimax_h3_video_task_records"`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	recorded, err := taskRepository.UpdateArchive(context.Background(), "task-id", models.VideoArchive{
		Status: "succeeded",
		TOSURL: "tos://archive-bucket/minimax-h3/archive/task-id.mp4",
	})
	if err != nil {
		t.Fatalf("UpdateArchive() error = %v", err)
	}
	if !recorded {
		t.Fatal("UpdateArchive() recorded = false, want true")
	}

	mock.ExpectExec(`UPDATE "minimax_h3_video_task_records"`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := taskRepository.MarkHandled(context.Background(), "task-id", "deleted"); err != nil {
		t.Fatalf("MarkHandled() error = %v", err)
	}
	mock.ExpectClose()
	if err := engine.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	engineClosed = true
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet() error = %v", err)
	}
}
