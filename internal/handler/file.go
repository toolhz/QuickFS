package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"quickfs/internal/database"
	"quickfs/internal/model"
	"quickfs/internal/service"
)

type FileHandler struct {
	shareDir string
}

func NewFileHandler(shareDir string) *FileHandler {
	return &FileHandler{shareDir: shareDir}
}

// GetFilesByDir godoc
// @Summary List files in a directory
// @Description Get list of files with metadata for a specific directory
// @Tags files
// @Accept json
// @Produce json
// @Param dir query string true "Directory name" example(datetime1)
// @Success 200 {object} model.StandardResponse{data=[]model.FileInfo}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files [get]
func (h *FileHandler) GetFilesByDir(c *gin.Context) {
	dir := c.Query("dir")
	if dir == "" {
		RespondBadRequest(c, "dir parameter is required")
		return
	}

	dirPath := filepath.Join(h.shareDir, dir)
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		RespondError(c, model.ErrDirectoryNotFound)
		return
	}

	files, err := database.GetFilesByDir(dir)
	if err != nil {
		RespondServerError(c, "failed to retrieve files")
		return
	}

	var fileInfos []*model.FileInfo
	for _, f := range files {
		fullPath := filepath.Join(h.shareDir, f.RelativePath)
		info, err := os.Stat(fullPath)
		if err != nil {
			continue
		}
		name := filepath.Base(f.RelativePath)
		fileInfos = append(fileInfos, service.GetFileInfoFromRecord(&f, name, info.Size()))
	}

	RespondSuccess(c, http.StatusOK, fileInfos)
}

// GetFileByUUID godoc
// @Summary Get file by UUID
// @Description Download or view a specific file by its UUID
// @Tags files
// @Accept json
// @Produce octet-stream
// @Param uuid path string true "File UUID" format(uuid) example(550e8400-e29b-41d4-a716-446655440000)
// @Success 200 {file} binary
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/files/{uuid} [get]
func (h *FileHandler) GetFileByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		RespondBadRequest(c, "uuid is required")
		return
	}

	record, err := database.GetFileByUUID(uuid)
	if err != nil {
		RespondServerError(c, "failed to retrieve file")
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

	c.Header("Content-Type", record.MimeType)
	c.Header("Content-Disposition", "inline; filename=\""+filepath.Base(record.RelativePath)+"\"")

	c.File(fullPath)
}
