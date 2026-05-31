package handler

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
	"quickfs/internal/service"
)

// UploadHandler 上传处理器
type UploadHandler struct {
	repo    repository.Repository
	shareDir string
}

// NewUploadHandler 创建上传处理器
func NewUploadHandler(repo repository.Repository, shareDir string) *UploadHandler {
	return &UploadHandler{
		repo:    repo,
		shareDir: shareDir,
	}
}

// UploadFile 上传文件
// @Summary 上传文件
// @Description 上传文件并生成唯一 UID 和访问链接
// @Tags upload
// @Accept multipart/form-data
// @Produce json
// @Param code formData string true "编码，用于关联分类"
// @Param file formData file true "文件"
// @Param folder_id formData int false "文件夹ID"
// @Success 200 {object} model.StandardResponse{data=model.UploadResponse}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/upload [post]
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// 获取编码
	code := c.PostForm("code")
	if code == "" {
		RespondBadRequest(c, "编码不能为空")
		return
	}

	// 获取文件夹ID（可选）
	var folderID *int64
	if folderIDStr := c.PostForm("folder_id"); folderIDStr != "" {
		var id int64
		if _, err := fmt.Sscanf(folderIDStr, "%d", &id); err == nil {
			// 验证文件夹是否存在
			folder, err := h.repo.GetFolderByID(id)
			if err != nil {
				RespondServerError(c, "验证文件夹失败")
				return
			}
			if folder != nil {
				folderID = &id
			}
		}
	}

	// 获取文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		RespondBadRequest(c, "请上传文件")
		return
	}
	defer file.Close()

	// 生成 UUID
	fileUUID := uuid.New().String()

	// 获取文件扩展名
	ext := filepath.Ext(header.Filename)
	originalName := header.Filename

	// 检测 MIME 类型
	mimeType := detectMimeTypeFromReader(file, ext)
	
	// 重置文件读取位置
	if seeker, ok := file.(io.Seeker); ok {
		seeker.Seek(0, io.SeekStart)
	}

	// 构建存储路径：按编码分目录存储
	storageDir := filepath.Join(h.shareDir, code)
	if folderID != nil {
		folder, _ := h.repo.GetFolderByID(*folderID)
		if folder != nil {
			storageDir = filepath.Join(h.shareDir, folder.Path)
		}
	}
	
	// 确保目录存在
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		middleware.Logger.Error("failed to create storage directory", zap.Error(err))
		RespondServerError(c, "创建存储目录失败")
		return
	}

	// 构建新文件名：UUID + 扩展名
	newFileName := fileUUID + ext
	filePath := filepath.Join(storageDir, newFileName)

	// 相对路径（用于数据库存储）
	relativePath := filepath.Join(code, newFileName)
	if folderID != nil {
		folder, _ := h.repo.GetFolderByID(*folderID)
		if folder != nil {
			relativePath = filepath.Join(folder.Path, newFileName)
		}
	}

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		middleware.Logger.Error("failed to create file", zap.Error(err))
		RespondServerError(c, "创建文件失败")
		return
	}
	defer dst.Close()

	// 复制文件内容
	written, err := io.Copy(dst, file)
	if err != nil {
		middleware.Logger.Error("failed to save file", zap.Error(err))
		RespondServerError(c, "保存文件失败")
		return
	}

	// 保存到数据库
	fileRecord := &model.FileRecord{
		FileUUID:     fileUUID,
		RelativePath: relativePath,
		MimeType:     mimeType,
		Code:         code,
		OriginalName: originalName,
		Size:         written,
		FolderID:     folderID,
	}

	if err := h.repo.InsertFile(fileRecord); err != nil {
		middleware.Logger.Error("failed to save file record", zap.Error(err))
		os.Remove(filePath) // 清理已上传的文件
		RespondServerError(c, "保存文件记录失败")
		return
	}

	// 生成访问链接（包含扩展名）
	accessURL := fmt.Sprintf("%s/f/%s%s", config.GetBaseURL(), fileUUID, ext)

	middleware.Logger.Info("file uploaded",
		zap.String("uuid", fileUUID),
		zap.String("code", code),
		zap.String("original_name", originalName),
		zap.Int64("size", written),
	)

	RespondSuccess(c, http.StatusOK, model.UploadResponse{
		UUID:         fileUUID,
		OriginalName: originalName,
		MimeType:     mimeType,
		Size:         written,
		Code:         code,
		AccessURL:    accessURL,
	})
}

// QueryByCode 根据编码查询文件
// @Summary 根据编码查询文件
// @Description 根据编码查询相关联的所有文件
// @Tags query
// @Accept json
// @Produce json
// @Param code path string true "编码"
// @Success 200 {object} model.StandardResponse{data=model.QueryByCodeResponse}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/query/{code} [get]
func (h *UploadHandler) QueryByCode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		RespondBadRequest(c, "编码不能为空")
		return
	}

	// 查询文件
	files, err := h.repo.GetFilesByCode(code)
	if err != nil {
		middleware.Logger.Error("failed to query files", zap.Error(err))
		RespondServerError(c, "查询文件失败")
		return
	}

	// 构建响应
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

	RespondSuccess(c, http.StatusOK, model.QueryByCodeResponse{
		Code:  code,
		Count: len(fileInfos),
		Files: fileInfos,
	})
}

// detectMimeTypeFromReader 从 Reader 检测 MIME 类型
func detectMimeTypeFromReader(file io.Reader, ext string) string {
	// 先尝试从扩展名检测
	if mimeType := service.DetectMimeType(ext); mimeType != "" && mimeType != "application/octet-stream" {
		return mimeType
	}

	// 读取前 512 字节检测
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "application/octet-stream"
	}
	
	mimeType := http.DetectContentType(buffer[:n])
	
	// 如果是通用的 octet-stream，尝试从扩展名推断
	if mimeType == "application/octet-stream" {
		ext = strings.ToLower(ext)
		switch ext {
		case ".jpg", ".jpeg":
			return "image/jpeg"
		case ".png":
			return "image/png"
		case ".gif":
			return "image/gif"
		case ".webp":
			return "image/webp"
		case ".svg":
			return "image/svg+xml"
		case ".mp4":
			return "video/mp4"
		case ".webm":
			return "video/webm"
		case ".mp3":
			return "audio/mpeg"
		case ".pdf":
			return "application/pdf"
		case ".doc":
			return "application/msword"
		case ".docx":
			return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		case ".xls":
			return "application/vnd.ms-excel"
		case ".xlsx":
			return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		case ".ppt":
			return "application/vnd.ms-powerpoint"
		case ".pptx":
			return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
		case ".zip":
			return "application/zip"
		case ".rar":
			return "application/x-rar-compressed"
		case ".7z":
			return "application/x-7z-compressed"
		}
	}

	return mimeType
}

// UploadMultipleFiles 批量上传文件
// @Summary 批量上传文件
// @Description 批量上传多个文件
// @Tags upload
// @Accept multipart/form-data
// @Produce json
// @Param code formData string true "编码"
// @Param files formData file true "文件列表" multiple
// @Success 200 {object} model.StandardResponse{data=[]model.UploadResponse}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/upload/batch [post]
func (h *UploadHandler) UploadMultipleFiles(c *gin.Context) {
	code := c.PostForm("code")
	if code == "" {
		RespondBadRequest(c, "编码不能为空")
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		RespondBadRequest(c, "无效的表单数据")
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		RespondBadRequest(c, "未提供文件")
		return
	}

	var responses []model.UploadResponse
	for _, fileHeader := range files {
		resp, err := h.processSingleFile(fileHeader, code, nil)
		if err != nil {
			middleware.Logger.Warn("failed to process file",
				zap.String("filename", fileHeader.Filename),
				zap.Error(err),
			)
			continue
		}
		responses = append(responses, resp)
	}

	RespondSuccess(c, http.StatusOK, responses)
}

func (h *UploadHandler) processSingleFile(header *multipart.FileHeader, code string, folderID *int64) (model.UploadResponse, error) {
	file, err := header.Open()
	if err != nil {
		return model.UploadResponse{}, err
	}
	defer file.Close()

	fileUUID := uuid.New().String()
	ext := filepath.Ext(header.Filename)
	originalName := header.Filename

	mimeType := detectMimeTypeFromReader(file, ext)
	if seeker, ok := file.(io.Seeker); ok {
		seeker.Seek(0, io.SeekStart)
	}

	storageDir := filepath.Join(h.shareDir, code)
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return model.UploadResponse{}, err
	}

	newFileName := fileUUID + ext
	filePath := filepath.Join(storageDir, newFileName)
	relativePath := filepath.Join(code, newFileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return model.UploadResponse{}, err
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		return model.UploadResponse{}, err
	}

	fileRecord := &model.FileRecord{
		FileUUID:     fileUUID,
		RelativePath: relativePath,
		MimeType:     mimeType,
		Code:         code,
		OriginalName: originalName,
		Size:         written,
		FolderID:     folderID,
	}

	if err := h.repo.InsertFile(fileRecord); err != nil {
		os.Remove(filePath)
		return model.UploadResponse{}, err
	}

	accessURL := fmt.Sprintf("%s/f/%s%s", config.GetBaseURL(), fileUUID, ext)

	return model.UploadResponse{
		UUID:         fileUUID,
		OriginalName: originalName,
		MimeType:     mimeType,
		Size:         written,
		Code:         code,
		AccessURL:    accessURL,
	}, nil
}
