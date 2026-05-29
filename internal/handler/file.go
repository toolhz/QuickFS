package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
	"quickfs/internal/service"
)

// FileHandler 文件处理器
type FileHandler struct {
	repo    repository.Repository
	shareDir string
}

// NewFileHandler 创建文件处理器
func NewFileHandler(repo repository.Repository, shareDir string) *FileHandler {
	return &FileHandler{repo: repo, shareDir: shareDir}
}

// ServeFile 通过 UUID 访问文件（公开访问，不需要 Token）
// @Summary 通过 UUID 访问文件
// @Description 通过 UUID 下载或查看文件（公开访问）
// @Tags files
// @Produce octet-stream
// @Param uuid path string true "文件 UUID"
// @Success 200 {file} binary
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /f/{uuid} [get]
func (h *FileHandler) ServeFile(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		RespondBadRequest(c, "UUID 不能为空")
		return
	}
	
	// 清理 UUID（移除可能的文件扩展名和路径部分）
	// URL 格式可能是：/f/{uuid} 或 /f/{uuid}.{ext} 或 /f/{uuid}/{filename}
	if idx := strings.Index(uuid, "/"); idx != -1 {
		uuid = uuid[:idx]
	}
	// 移除文件扩展名（如 .png, .jpg 等）
	if idx := strings.LastIndex(uuid, "."); idx != -1 {
		// 检查扩展名长度，确保是有效的扩展名（最多4个字符，如 .png, .jpg, .pdf）
		if len(uuid) - idx <= 5 {
			uuid = uuid[:idx]
		}
	}

	record, err := h.repo.GetFileByUUID(uuid)
	if err != nil {
		RespondServerError(c, "获取文件失败")
		return
	}

	if record == nil {
		RespondError(c, model.ErrNotFound)
		return
	}

	fullPath := filepath.Join(h.shareDir, record.RelativePath)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		RespondError(c, model.ErrNotFound)
		return
	}

	// 设置响应头
	c.Header("Content-Type", record.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", record.OriginalName))
	c.Header("Cache-Control", "public, max-age=31536000") // 缓存一年

	c.File(fullPath)
}

// GetFileInfo 获取文件信息
// @Summary 获取文件信息
// @Description 获取文件的详细信息
// @Tags files
// @Produce json
// @Param uuid path string true "文件 UUID"
// @Success 200 {object} model.StandardResponse{data=model.FileInfo}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files/{uuid} [get]
func (h *FileHandler) GetFileInfo(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		RespondBadRequest(c, "UUID 不能为空")
		return
	}

	record, err := h.repo.GetFileByUUID(uuid)
	if err != nil {
		RespondServerError(c, "获取文件失败")
		return
	}

	if record == nil {
		RespondError(c, model.ErrNotFound)
		return
	}

	accessURL := fmt.Sprintf("%s/f/%s%s", config.GetBaseURL(), record.FileUUID, filepath.Ext(record.OriginalName))

	RespondSuccess(c, http.StatusOK, model.FileInfo{
		UUID:         record.FileUUID,
		Name:         filepath.Base(record.RelativePath),
		Path:         record.RelativePath,
		MimeType:     record.MimeType,
		Size:         record.Size,
		Code:         record.Code,
		OriginalName: record.OriginalName,
		AccessURL:    accessURL,
	})
}

// ListFiles 列出文件
// @Summary 列出文件
// @Description 分页列出所有文件
// @Tags files
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Param folder_id query int false "文件夹ID"
// @Param search query string false "搜索关键词"
// @Success 200 {object} model.StandardResponse{data=map[string]interface{}}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files [get]
func (h *FileHandler) ListFiles(c *gin.Context) {
	page := 1
	limit := 20
	folderID := int64(0)
	search := c.Query("search")

	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
		if page < 1 {
			page = 1
		}
	}
	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
		if limit > 100 {
			limit = 100
		}
	}
	if f := c.Query("folder_id"); f != "" && f != "null" && f != "" {
		fmt.Sscanf(f, "%d", &folderID)
	}

	offset := (page - 1) * limit

	var files []model.FileRecord
	var total int64
	var err error

	if folderID > 0 {
		files, total, err = h.repo.ListFilesByFolder(folderID, limit, offset, search)
	} else {
		files, total, err = h.repo.ListFilesWithSearch(search, limit, offset)
	}

	if err != nil {
		middleware.Logger.Error("failed to list files", zap.Error(err))
		RespondServerError(c, "获取文件列表失败")
		return
	}

	var fileInfos []model.FileInfo
	for _, f := range files {
		accessURL := fmt.Sprintf("%s/f/%s%s", config.GetBaseURL(), f.FileUUID, filepath.Ext(f.OriginalName))
		fileInfos = append(fileInfos, model.FileInfo{
			UUID:         f.FileUUID,
			Name:         filepath.Base(f.RelativePath),
			Path:         f.RelativePath,
			MimeType:     f.MimeType,
			Size:         f.Size,
			Code:         f.Code,
			OriginalName: f.OriginalName,
			AccessURL:    accessURL,
		})
	}

	// 获取文件夹列表（仅根目录）
	folders, err := h.repo.ListAllFolders()
	if err != nil {
		middleware.Logger.Error("failed to list folders", zap.Error(err))
	}

	RespondSuccess(c, http.StatusOK, gin.H{
		"files":  fileInfos,
		"folders": folders,
		"total":   total,
		"page":    page,
		"limit":   limit,
	})
}

// DeleteFile 删除文件
// @Summary 删除文件
// @Description 删除指定文件
// @Tags files
// @Produce json
// @Param uuid path string true "文件 UUID"
// @Success 200 {object} model.StandardResponse
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files/{uuid} [delete]
func (h *FileHandler) DeleteFile(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		RespondBadRequest(c, "UUID 不能为空")
		return
	}

	record, err := h.repo.GetFileByUUID(uuid)
	if err != nil {
		RespondServerError(c, "获取文件失败")
		return
	}

	if record == nil {
		RespondError(c, model.ErrNotFound)
		return
	}

	// 删除物理文件
	fullPath := filepath.Join(h.shareDir, record.RelativePath)
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		middleware.Logger.Warn("failed to remove file", zap.Error(err))
	}

	// 从数据库删除
	if err := h.repo.DeleteFile(uuid); err != nil {
		middleware.Logger.Error("failed to delete file record", zap.Error(err))
		RespondServerError(c, "删除文件失败")
		return
	}

	middleware.Logger.Info("file deleted", zap.String("uuid", uuid))

	RespondSuccess(c, http.StatusOK, gin.H{"message": "文件已删除"})
}

// GetFilesByDir 获取目录下的文件（兼容旧接口）
// @Summary 获取目录下的文件
// @Description 获取指定目录下的文件列表
// @Tags files
// @Produce json
// @Param dir query string true "目录名称"
// @Success 200 {object} model.StandardResponse{data=[]model.FileInfo}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files/dir [get]
func (h *FileHandler) GetFilesByDir(c *gin.Context) {
	dir := c.Query("dir")
	if dir == "" {
		RespondBadRequest(c, "目录参数不能为空")
		return
	}

	dirPath := filepath.Join(h.shareDir, dir)
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		RespondError(c, model.ErrDirectoryNotFound)
		return
	}

	// 使用编码查询
	files, err := h.repo.GetFilesByCode(dir)
	if err != nil {
		RespondServerError(c, "获取文件列表失败")
		return
	}

	var fileInfos []model.FileInfo
	for _, f := range files {
		fullPath := filepath.Join(h.shareDir, f.RelativePath)
		info, err := os.Stat(fullPath)
		if err != nil {
			continue
		}
		name := filepath.Base(f.RelativePath)
		fileInfos = append(fileInfos, *service.GetFileInfoFromRecord(&f, name, info.Size()))
	}

	RespondSuccess(c, http.StatusOK, fileInfos)
}
