package model

import (
	"time"
)

type FileRecord struct {
	ID          int64     `json:"id"`
	FileUUID    string    `json:"file_uuid"`
	RelativePath string   `json:"relative_path"`
	MimeType    string    `json:"mime_type"`
	CreatedAt   time.Time `json:"created_at"`
}

type FileInfo struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}
