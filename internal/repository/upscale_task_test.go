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

// TestXORMUpscaleTaskRepositoryExecutesPostgresWrites 验证超分任务创建和结果刷新写入独立表。
func TestXORMUpscaleTaskRepositoryExecutesPostgresWrites(t *testing.T) {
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

	upscaleRepository := NewXORMUpscaleTaskRepository(
		engine,
		true,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	mock.ExpectQuery(`INSERT INTO "minimax_h3_video_upscale_task_records"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if err := upscaleRepository.Create(
		context.Background(),
		models.VideoUpscaleSubmitInput{
			VideoUpscaleTaskInput: models.VideoUpscaleTaskInput{
				VideoURL:   "https://example.com/input.mp4",
				Resolution: "4k",
			},
			TargetWidth:    3840,
			TargetHeight:   2160,
			OutputTOSPath:  "tos://bucket/results/",
			OutputBasename: "upscale-123",
		},
		models.CreateVideoUpscaleTaskOutput{
			TaskID:       "task-123",
			TaskStatus:   "PENDING",
			BusinessCode: "0",
		},
	); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	processed := true
	mock.ExpectExec(`UPDATE "minimax_h3_video_upscale_task_records"`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := upscaleRepository.UpdateTask(context.Background(), models.VideoUpscaleTask{
		TaskID:            "task-123",
		TaskStatus:        "COMPLETED",
		SubmitTime:        "2026-08-16T10:00:00+08:00",
		EndTime:           "2026-08-16T10:03:00+08:00",
		BusinessCode:      "0",
		OutputVideoTOSURL: "tos://bucket/results/output.mp4",
		OutputVideoURL:    "https://example.com/output.mp4",
		Processed:         &processed,
	}); err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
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
