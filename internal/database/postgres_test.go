package database

import (
	"testing"

	"xorm.io/xorm"

	"mcp-minimax-h3/internal/models"
)

// TestVideoTaskRecordSchemaMapping 验证 XORM 可在不连接数据库时正确解析任务记录表结构。
func TestVideoTaskRecordSchemaMapping(t *testing.T) {
	engine, err := xorm.NewEngine(
		"pgx",
		"postgres://minimax_h3:test@127.0.0.1:5432/minimax_h3_test?sslmode=disable",
	)
	if err != nil {
		t.Fatalf("NewEngine() error = %v", err)
	}
	defer func() {
		if err := engine.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	}()

	table, err := engine.TableInfo(new(models.VideoTaskRecord))
	if err != nil {
		t.Fatalf("TableInfo() error = %v", err)
	}
	if table.Name != "minimax_h3_video_task_records" {
		t.Fatalf("table name = %q", table.Name)
	}
	if table.Deleted != "" {
		t.Fatalf("deleted column %q was interpreted as XORM soft-delete control", table.Deleted)
	}
	for _, column := range []string{
		"id",
		"task_id",
		"status",
		"aigc_watermark",
		"task_type",
		"request_payload",
		"response_payload",
		"archive_status",
		"archived_video_tos_url",
		"archive_error",
		"archive_attempted_at",
		"archived_at",
		"deleted",
		"created_at",
		"updated_at",
	} {
		if table.GetColumn(column) == nil {
			t.Fatalf("column %q was not mapped", column)
		}
	}
}

// TestVideoUpscaleTaskRecordSchemaMapping 验证 XORM 正确解析独立的视频超分任务记录表。
func TestVideoUpscaleTaskRecordSchemaMapping(t *testing.T) {
	engine, err := xorm.NewEngine(
		"pgx",
		"postgres://minimax_h3:test@127.0.0.1:5432/minimax_h3_test?sslmode=disable",
	)
	if err != nil {
		t.Fatalf("NewEngine() error = %v", err)
	}
	defer func() {
		if err := engine.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	}()

	table, err := engine.TableInfo(new(models.VideoUpscaleTaskRecord))
	if err != nil {
		t.Fatalf("TableInfo() error = %v", err)
	}
	if table.Name != "minimax_h3_video_upscale_task_records" {
		t.Fatalf("table name = %q", table.Name)
	}
	for _, column := range []string{
		"id",
		"task_id",
		"status",
		"video_url",
		"resolution",
		"target_width",
		"target_height",
		"output_tos_path",
		"output_basename",
		"output_video_tos_url",
		"output_video_url",
		"processed",
		"created_at",
		"updated_at",
	} {
		if table.GetColumn(column) == nil {
			t.Fatalf("column %q was not mapped", column)
		}
	}
}
