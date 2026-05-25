package service

import (
	"net/http"
	"path/filepath"

	"quickfs/internal/model"
)

func DetectMimeType(ext string, data []byte) string {
	mimeFromExt := getMimeFromExtension(ext)
	if mimeFromExt != "" {
		return mimeFromExt
	}

	if len(data) > 0 {
		return http.DetectContentType(data)
	}

	return "application/octet-stream"
}

func getMimeFromExtension(ext string) string {
	extMap := map[string]string{
		".txt":  "text/plain",
		".html": "text/html",
		".htm":  "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".xml":  "application/xml",
		".pdf":  "application/pdf",
		".zip":  "application/zip",
		".tar":  "application/x-tar",
		".gz":   "application/gzip",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".bmp":  "image/bmp",
		".svg":  "image/svg+xml",
		".ico":  "image/x-icon",
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".mp4":  "video/mp4",
		".avi":  "video/x-msvideo",
		".mov":  "video/quicktime",
		".flv":  "video/x-flv",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".ppt":  "application/vnd.ms-powerpoint",
		".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	}

	return extMap[ext]
}

func GetFileInfoFromRecord(record *model.FileRecord, name string, size int64) *model.FileInfo {
	return &model.FileInfo{
		UUID:     record.FileUUID,
		Name:     name,
		Path:     record.RelativePath,
		MimeType: record.MimeType,
		Size:     size,
	}
}

func GetExtension(filename string) string {
	ext := filepath.Ext(filename)
	return ext
}
