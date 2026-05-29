package model

import (
	"time"
)

// FileRecord 文件记录
type FileRecord struct {
	ID           int64     `json:"id"`
	FileUUID     string    `json:"file_uuid"`
	RelativePath string    `json:"relative_path"`
	MimeType     string    `json:"mime_type"`
	Code         string    `json:"code"`         // 用户提供的编码，用于关联分类
	OriginalName string    `json:"original_name"` // 原始文件名
	Size         int64     `json:"size"`
	FolderID     *int64    `json:"folder_id"`    // 所属文件夹ID
	CreatedAt    time.Time `json:"created_at"`
}

// FileInfo 文件信息响应
type FileInfo struct {
	UUID         string `json:"uuid"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	MimeType     string `json:"mime_type"`
	Size         int64  `json:"size"`
	Code         string `json:"code"`
	OriginalName string `json:"original_name"`
	AccessURL    string `json:"access_url"` // 访问链接
}

// Folder 文件夹
type Folder struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ParentID  *int64    `json:"parent_id"`
	Code      string    `json:"code"`      // 关联编码
	Path      string    `json:"path"`      // 文件夹路径
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Token API Token
type Token struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// UploadRequest 上传请求
type UploadRequest struct {
	Code string `form:"code" binding:"required"` // 用户编码，必填
}

// UploadResponse 上传响应
type UploadResponse struct {
	UUID         string `json:"uuid"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	Size         int64  `json:"size"`
	Code         string `json:"code"`
	AccessURL    string `json:"access_url"`
}

// QueryByCodeResponse 按编码查询响应
type QueryByCodeResponse struct {
	Code   string      `json:"code"`
	Count  int         `json:"count"`
	Files  []FileInfo  `json:"files"`
}

// CreateFolderRequest 创建文件夹请求
type CreateFolderRequest struct {
	Name     string `json:"name" binding:"required"`
	ParentID *int64 `json:"parent_id"`
	Code     string `json:"code"` // 可选编码
}

// FolderResponse 文件夹响应
type FolderResponse struct {
	ID       int64           `json:"id"`
	Name     string          `json:"name"`
	ParentID *int64          `json:"parent_id"`
	Code     string          `json:"code"`
	Path     string          `json:"path"`
	Children []FolderResponse `json:"children,omitempty"`
}
