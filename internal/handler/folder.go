package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
)

// FolderHandler 文件夹处理器
type FolderHandler struct {
	repo     repository.Repository
	shareDir string
}

// NewFolderHandler 创建文件夹处理器
func NewFolderHandler(repo repository.Repository, shareDir string) *FolderHandler {
	return &FolderHandler{
		repo:     repo,
		shareDir: shareDir,
	}
}

// CreateFolder 创建文件夹
// @Summary 创建文件夹
// @Description 创建新的文件夹
// @Tags folder
// @Accept json
// @Produce json
// @Param folder body model.CreateFolderRequest true "文件夹信息"
// @Success 200 {object} model.StandardResponse{data=model.FolderResponse}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/folders [post]
func (h *FolderHandler) CreateFolder(c *gin.Context) {
	var req model.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondBadRequest(c, "请求体无效")
		return
	}

	if req.Name == "" {
		RespondBadRequest(c, "文件夹名称不能为空")
		return
	}

	// 构建文件夹路径
	var folderPath string
	if req.ParentID != nil {
		parent, err := h.repo.GetFolderByID(*req.ParentID)
		if err != nil {
			RespondServerError(c, "获取父文件夹失败")
			return
		}
		if parent == nil {
			RespondBadRequest(c, "父文件夹不存在")
			return
		}
		folderPath = filepath.Join(parent.Path, req.Name)
	} else {
		folderPath = req.Name
	}

	// 检查物理目录是否存在，不存在则创建
	physicalPath := filepath.Join(h.shareDir, folderPath)
	if err := os.MkdirAll(physicalPath, 0755); err != nil {
		middleware.Logger.Error("failed to create folder", zap.Error(err))
		RespondServerError(c, "创建文件夹失败")
		return
	}

	// 保存到数据库
	folder := &model.Folder{
		Name:     req.Name,
		ParentID: req.ParentID,
		Code:     req.Code,
		Path:     folderPath,
	}

	if err := h.repo.InsertFolder(folder); err != nil {
		middleware.Logger.Error("failed to save folder", zap.Error(err))
		RespondServerError(c, "保存文件夹失败")
		return
	}

	middleware.Logger.Info("folder created",
		zap.Int64("id", folder.ID),
		zap.String("name", folder.Name),
		zap.String("path", folderPath),
	)

	RespondSuccess(c, http.StatusCreated, model.FolderResponse{
		ID:       folder.ID,
		Name:     folder.Name,
		ParentID: folder.ParentID,
		Code:     folder.Code,
		Path:     folder.Path,
	})
}

// ListFolders 列出文件夹
// @Summary 列出文件夹
// @Description 列出所有文件夹或指定父文件夹下的子文件夹
// @Tags folder
// @Accept json
// @Produce json
// @Param parent_id query int false "父文件夹ID，不传则列出根文件夹"
// @Success 200 {object} model.StandardResponse{data=[]model.FolderResponse}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/folders [get]
func (h *FolderHandler) ListFolders(c *gin.Context) {
	var parentID *int64
	if pid := c.Query("parent_id"); pid != "" {
		var id int64
		if _, err := fmt.Sscanf(pid, "%d", &id); err == nil {
			parentID = &id
		}
	}

	folders, err := h.repo.GetFoldersByParent(parentID)
	if err != nil {
		middleware.Logger.Error("failed to list folders", zap.Error(err))
		RespondServerError(c, "获取文件夹列表失败")
		return
	}

	var responses []model.FolderResponse
	for _, f := range folders {
		responses = append(responses, model.FolderResponse{
			ID:       f.ID,
			Name:     f.Name,
			ParentID: f.ParentID,
			Code:     f.Code,
			Path:     f.Path,
		})
	}

	RespondSuccess(c, http.StatusOK, responses)
}

// GetFolderTree 获取文件夹树
// @Summary 获取文件夹树
// @Description 获取完整的文件夹树结构
// @Tags folder
// @Accept json
// @Produce json
// @Success 200 {object} model.StandardResponse{data=[]model.FolderResponse}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/folders/tree [get]
func (h *FolderHandler) GetFolderTree(c *gin.Context) {
	folders, err := h.repo.ListAllFolders()
	if err != nil {
		middleware.Logger.Error("failed to list folders", zap.Error(err))
		RespondServerError(c, "获取文件夹列表失败")
		return
	}

	// 构建树结构
	tree := h.buildFolderTree(folders, nil)
	RespondSuccess(c, http.StatusOK, tree)
}

func (h *FolderHandler) buildFolderTree(folders []model.Folder, parentID *int64) []model.FolderResponse {
	var result []model.FolderResponse
	for _, f := range folders {
		if (parentID == nil && f.ParentID == nil) || (parentID != nil && f.ParentID != nil && *f.ParentID == *parentID) {
			node := model.FolderResponse{
				ID:       f.ID,
				Name:     f.Name,
				ParentID: f.ParentID,
				Code:     f.Code,
				Path:     f.Path,
			}
			// 递归获取子文件夹
			children := h.buildFolderTree(folders, &f.ID)
			if len(children) > 0 {
				node.Children = children
			}
			result = append(result, node)
		}
	}
	return result
}

// DeleteFolder 删除文件夹
// @Summary 删除文件夹
// @Description 删除文件夹（必须为空）
// @Tags folder
// @Accept json
// @Produce json
// @Param id path int true "文件夹ID"
// @Success 200 {object} model.StandardResponse
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/folders/{id} [delete]
func (h *FolderHandler) DeleteFolder(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		RespondBadRequest(c, "无效的文件夹ID")
		return
	}

	// 检查文件夹是否存在
	folder, err := h.repo.GetFolderByID(id)
	if err != nil {
		RespondServerError(c, "获取文件夹失败")
		return
	}
	if folder == nil {
		RespondNotFound(c, "文件夹不存在")
		return
	}

	// 检查是否有子文件夹
	children, err := h.repo.GetFoldersByParent(&id)
	if err != nil {
		RespondServerError(c, "检查子文件夹失败")
		return
	}
	if len(children) > 0 {
		RespondBadRequest(c, "文件夹包含子文件夹，请先删除子文件夹")
		return
	}

	// 检查是否有文件
	files, err := h.repo.GetFilesByFolder(id)
	if err != nil {
		RespondServerError(c, "检查文件失败")
		return
	}
	if len(files) > 0 {
		RespondBadRequest(c, "文件夹包含文件，请先删除文件")
		return
	}

	// 删除物理目录
	physicalPath := filepath.Join(h.shareDir, folder.Path)
	if err := os.Remove(physicalPath); err != nil && !os.IsNotExist(err) {
		middleware.Logger.Warn("failed to remove physical folder", zap.Error(err))
	}

	// 从数据库删除
	if err := h.repo.DeleteFolder(id); err != nil {
		middleware.Logger.Error("failed to delete folder", zap.Error(err))
		RespondServerError(c, "删除文件夹失败")
		return
	}

	middleware.Logger.Info("folder deleted", zap.Int64("id", id), zap.String("path", folder.Path))

	RespondSuccess(c, http.StatusOK, gin.H{"message": "文件夹已删除"})
}

// GetFolderFiles 获取文件夹内的文件
// @Summary 获取文件夹内的文件
// @Description 获取指定文件夹内的所有文件
// @Tags folder
// @Accept json
// @Produce json
// @Param id path int true "文件夹ID"
// @Success 200 {object} model.StandardResponse{data=[]model.FileInfo}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/folders/{id}/files [get]
func (h *FolderHandler) GetFolderFiles(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		RespondBadRequest(c, "无效的文件夹ID")
		return
	}

	files, err := h.repo.GetFilesByFolder(id)
	if err != nil {
		RespondServerError(c, "获取文件失败")
		return
	}

	var fileInfos []model.FileInfo
	for _, f := range files {
		fileInfos = append(fileInfos, model.FileInfo{
			UUID:         f.FileUUID,
			Name:         filepath.Base(f.RelativePath),
			Path:         f.RelativePath,
			MimeType:     f.MimeType,
			Size:         f.Size,
			Code:         f.Code,
			OriginalName: f.OriginalName,
		})
	}

	RespondSuccess(c, http.StatusOK, fileInfos)
}
