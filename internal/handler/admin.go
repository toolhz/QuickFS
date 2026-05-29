package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/middleware"
	"quickfs/internal/repository"
	"quickfs/internal/service"
)

// AdminHandler 管理员处理器
type AdminHandler struct {
	repo     repository.Repository
	shareDir string
}

// NewAdminHandler 创建管理员处理器
func NewAdminHandler(repo repository.Repository, shareDir string) *AdminHandler {
	return &AdminHandler{repo: repo, shareDir: shareDir}
}

// ScanFiles 扫描文件目录
// @Summary 扫描文件目录
// @Description 手动触发文件目录扫描，将新文件同步到数据库
// @Tags admin
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=service.ScanResult}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/admin/scan [post]
func (h *AdminHandler) ScanFiles(c *gin.Context) {
	middleware.Logger.Info("manual file scan triggered")

	scanner := service.NewFileScanner(h.repo, h.shareDir)
	result, err := scanner.ScanAndSync()
	if err != nil {
		middleware.Logger.Error("file scan failed", zap.Error(err))
		RespondServerError(c, "文件扫描失败")
		return
	}

	RespondSuccess(c, http.StatusOK, result)
}

// GetStats 获取系统统计信息
// @Summary 获取系统统计
// @Description 获取文件数量、用户数量等统计信息
// @Tags admin
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=map[string]interface{}}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/admin/stats [get]
func (h *AdminHandler) GetStats(c *gin.Context) {
	// 获取文件列表（只取数量）
	files, err := h.repo.ListFiles(1000000, 0)
	if err != nil {
		middleware.Logger.Error("failed to get file stats", zap.Error(err))
		RespondServerError(c, "获取统计信息失败")
		return
	}

	// 计算总存储大小
	var totalSize int64
	for _, f := range files {
		totalSize += f.Size
	}

	// 获取用户列表
	users, err := h.repo.ListUsers()
	if err != nil {
		middleware.Logger.Error("failed to get user stats", zap.Error(err))
		RespondServerError(c, "获取统计信息失败")
		return
	}

	// 获取文件夹列表
	folders, err := h.repo.ListAllFolders()
	if err != nil {
		middleware.Logger.Error("failed to get folder stats", zap.Error(err))
		RespondServerError(c, "获取统计信息失败")
		return
	}

	RespondSuccess(c, http.StatusOK, gin.H{
		"total_files":   len(files),
		"total_users":   len(users),
		"total_folders": len(folders),
		"total_size":    totalSize,
	})
}
