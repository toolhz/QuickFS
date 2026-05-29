package service

import (
	"net/http"
	"path/filepath"
	"strings"

	"quickfs/internal/config"
	"quickfs/internal/model"
)

// DetectMimeType 根据扩展名检测 MIME 类型
func DetectMimeType(ext string) string {
	mimeFromExt := getMimeFromExtension(ext)
	if mimeFromExt != "" {
		return mimeFromExt
	}
	return "application/octet-stream"
}

// DetectMimeTypeWithContent 根据扩展名和内容检测 MIME 类型
func DetectMimeTypeWithContent(ext string, data []byte) string {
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
		".txt":   "text/plain",
		".html":  "text/html",
		".htm":   "text/html",
		".css":   "text/css",
		".js":    "application/javascript",
		".json":  "application/json",
		".xml":   "application/xml",
		".pdf":   "application/pdf",
		".zip":   "application/zip",
		".tar":   "application/x-tar",
		".gz":    "application/gzip",
		".rar":   "application/x-rar-compressed",
		".7z":    "application/x-7z-compressed",
		".jpg":   "image/jpeg",
		".jpeg":  "image/jpeg",
		".png":   "image/png",
		".gif":   "image/gif",
		".bmp":   "image/bmp",
		".webp":  "image/webp",
		".svg":   "image/svg+xml",
		".ico":   "image/x-icon",
		".mp3":   "audio/mpeg",
		".wav":   "audio/wav",
		".ogg":   "audio/ogg",
		".m4a":   "audio/mp4",
		".flac":  "audio/flac",
		".mp4":   "video/mp4",
		".avi":   "video/x-msvideo",
		".mov":   "video/quicktime",
		".flv":   "video/x-flv",
		".webm":  "video/webm",
		".mkv":   "video/x-matroska",
		".doc":   "application/msword",
		".docx":  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":   "application/vnd.ms-excel",
		".xlsx":  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".ppt":   "application/vnd.ms-powerpoint",
		".pptx":  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		".odt":   "application/vnd.oasis.opendocument.text",
		".ods":   "application/vnd.oasis.opendocument.spreadsheet",
		".odp":   "application/vnd.oasis.opendocument.presentation",
		".epub":  "application/epub+zip",
		".mobi":  "application/x-mobipocket-ebook",
		".rtf":   "application/rtf",
		".csv":   "text/csv",
		".tsv":   "text/tab-separated-values",
	}

	return extMap[ext]
}

// GetFileInfoFromRecord 从数据库记录获取文件信息
func GetFileInfoFromRecord(record *model.FileRecord, name string, size int64) *model.FileInfo {
	accessURL := ""
	if config.AppCfg != nil {
		// 添加文件后缀到 URL，使链接更友好
		ext := filepath.Ext(record.OriginalName)
		if ext == "" {
			ext = filepath.Ext(record.RelativePath)
		}
		// 清理后缀中的特殊字符
		ext = strings.TrimLeft(ext, ".")
		if ext != "" {
			accessURL = config.GetBaseURL() + "/f/" + record.FileUUID + "/" + name
		} else {
			accessURL = config.GetBaseURL() + "/f/" + record.FileUUID
		}
	}
	
	return &model.FileInfo{
		UUID:         record.FileUUID,
		Name:         name,
		Path:         record.RelativePath,
		MimeType:     record.MimeType,
		Size:         size,
		Code:         record.Code,
		OriginalName: record.OriginalName,
		AccessURL:    accessURL,
	}
}

// GetExtension 获取文件扩展名
func GetExtension(filename string) string {
	return filepath.Ext(filename)
}
