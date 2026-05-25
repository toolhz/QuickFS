package database

import (
	"os"
	"path/filepath"
	"testing"

	"quickfs/internal/config"
	"quickfs/internal/model"
)

func setupTestDB(t *testing.T) func() {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := &config.DatabaseConfig{
		Path:            dbPath,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
	}

	if err := InitDB(cfg); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}

	cleanup := func() {
		Close()
		os.RemoveAll(tmpDir)
	}

	return cleanup
}

func TestInitDB(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	if DB == nil {
		t.Error("DB should not be nil")
	}

	if err := DB.Ping(); err != nil {
		t.Errorf("DB.Ping() failed: %v", err)
	}
}

func TestInsertAndGetFile(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	record := &model.FileRecord{
		FileUUID:     "test-uuid-1234-5678",
		RelativePath: "test/dir/file.txt",
		MimeType:     "text/plain",
	}

	if err := InsertFile(record); err != nil {
		t.Fatalf("InsertFile failed: %v", err)
	}

	retrieved, err := GetFileByUUID("test-uuid-1234-5678")
	if err != nil {
		t.Fatalf("GetFileByUUID failed: %v", err)
	}

	if retrieved == nil {
		t.Fatal("retrieved file should not be nil")
	}

	if retrieved.FileUUID != record.FileUUID {
		t.Errorf("FileUUID = %q; want %q", retrieved.FileUUID, record.FileUUID)
	}

	if retrieved.RelativePath != record.RelativePath {
		t.Errorf("RelativePath = %q; want %q", retrieved.RelativePath, record.RelativePath)
	}

	if retrieved.MimeType != record.MimeType {
		t.Errorf("MimeType = %q; want %q", retrieved.MimeType, record.MimeType)
	}
}

func TestGetFileByUUIDNotFound(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	retrieved, err := GetFileByUUID("non-existent-uuid")
	if err != nil {
		t.Fatalf("GetFileByUUID failed: %v", err)
	}

	if retrieved != nil {
		t.Error("retrieved should be nil for non-existent UUID")
	}
}

func TestFileExists(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	record := &model.FileRecord{
		FileUUID:     "test-uuid-exists",
		RelativePath: "test/exists.txt",
		MimeType:     "text/plain",
	}

	if err := InsertFile(record); err != nil {
		t.Fatalf("InsertFile failed: %v", err)
	}

	exists, err := FileExists("test-uuid-exists")
	if err != nil {
		t.Fatalf("FileExists failed: %v", err)
	}

	if !exists {
		t.Error("FileExists should return true for existing file")
	}

	exists, err = FileExists("non-existent-uuid")
	if err != nil {
		t.Fatalf("FileExists failed: %v", err)
	}

	if exists {
		t.Error("FileExists should return false for non-existent file")
	}
}

func TestDeleteFile(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	record := &model.FileRecord{
		FileUUID:     "test-uuid-delete",
		RelativePath: "test/delete.txt",
		MimeType:     "text/plain",
	}

	if err := InsertFile(record); err != nil {
		t.Fatalf("InsertFile failed: %v", err)
	}

	if err := DeleteFile("test-uuid-delete"); err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}

	retrieved, err := GetFileByUUID("test-uuid-delete")
	if err != nil {
		t.Fatalf("GetFileByUUID failed: %v", err)
	}

	if retrieved != nil {
		t.Error("file should be deleted")
	}
}

func TestGetFilesByDir(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	files := []model.FileRecord{
		{FileUUID: "uuid-1", RelativePath: "dir1/file1.txt", MimeType: "text/plain"},
		{FileUUID: "uuid-2", RelativePath: "dir1/file2.txt", MimeType: "text/plain"},
		{FileUUID: "uuid-3", RelativePath: "dir2/file3.txt", MimeType: "text/plain"},
	}

	for _, f := range files {
		if err := InsertFile(&f); err != nil {
			t.Fatalf("InsertFile failed: %v", err)
		}
	}

	retrieved, err := GetFilesByDir("dir1")
	if err != nil {
		t.Fatalf("GetFilesByDir failed: %v", err)
	}

	if len(retrieved) != 2 {
		t.Errorf("expected 2 files in dir1, got %d", len(retrieved))
	}

	retrieved, err = GetFilesByDir("nonexistent")
	if err != nil {
		t.Fatalf("GetFilesByDir failed for nonexistent dir: %v", err)
	}

	if len(retrieved) != 0 {
		t.Errorf("expected 0 files in nonexistent dir, got %d", len(retrieved))
	}
}
