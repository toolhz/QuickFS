package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectMimeType(t *testing.T) {
	tests := []struct {
		ext      string
		data     []byte
		expected string
	}{
		{".txt", []byte("hello world"), "text/plain"},
		{".html", []byte("<html>"), "text/html"},
		{".json", []byte(`{"key":"value"}`), "application/json"},
		{".jpg", []byte{0xFF, 0xD8, 0xFF}, "image/jpeg"},
		{".png", []byte{0x89, 0x50, 0x4E}, "image/png"},
		{".gif", []byte("GIF89a"), "image/gif"},
		{".pdf", []byte("%PDF-1.4"), "application/pdf"},
		{".mp3", []byte("ID3"), "audio/mpeg"},
		{".mp4", []byte{0x00, 0x00, 0x00}, "video/mp4"},
		{".xyz", nil, "application/octet-stream"},
		{"", []byte("hello"), "text/plain; charset=utf-8"},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			result := DetectMimeType(tt.ext, tt.data)
			if result != tt.expected && !containsExpected(result, tt.expected) {
				t.Errorf("DetectMimeType(%q, %v) = %q; want %q", tt.ext, tt.data, result, tt.expected)
			}
		})
	}
}

func containsExpected(result, expected string) bool {
	if expected == "text/plain; charset=utf-8" {
		return result == "text/plain; charset=utf-8" || result == "text/plain"
	}
	return result == expected
}

func TestGetExtension(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"test.txt", ".txt"},
		{"test.html", ".html"},
		{"test", ""},
		{"test.tar.gz", ".gz"},
		{".hidden", ""},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := GetExtension(tt.filename)
			if result != tt.expected {
				t.Errorf("GetExtension(%q) = %q; want %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestGenerateUUIDFromPath(t *testing.T) {
	path1 := "dir1/file1.txt"
	path2 := "dir2/file2.txt"
	path3 := "dir1/file1.txt"

	uuid1 := generateUUIDFromPath(path1)
	uuid2 := generateUUIDFromPath(path2)
	uuid3 := generateUUIDFromPath(path3)

	if uuid1 == uuid2 {
		t.Error("different paths should generate different UUIDs")
	}

	if uuid1 != uuid3 {
		t.Error("same paths should generate same UUIDs")
	}

	if len(uuid1) != 36 {
		t.Errorf("UUID should be 36 characters, got %d", len(uuid1))
	}
}

func TestFileScanner(t *testing.T) {
	tmpDir := t.TempDir()

	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	testFile1 := filepath.Join(tmpDir, "test1.txt")
	if err := os.WriteFile(testFile1, []byte("test content"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	testFile2 := filepath.Join(subDir, "test2.txt")
	if err := os.WriteFile(testFile2, []byte("test content 2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	scanner := NewFileScanner(tmpDir)
	if err := scanner.ScanAndSync(); err != nil {
		t.Fatalf("ScanAndSync failed: %v", err)
	}
}
