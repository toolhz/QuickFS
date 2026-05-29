package service

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gofrs/uuid"
	"go.uber.org/zap"

	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
)

// FileScanner 文件扫描器
type FileScanner struct {
	repo     repository.Repository
	shareDir string
}

// NewFileScanner 创建文件扫描器
func NewFileScanner(repo repository.Repository, shareDir string) *FileScanner {
	return &FileScanner{repo: repo, shareDir: shareDir}
}

// ScanAndSync 扫描目录并同步到数据库
func (fs *FileScanner) ScanAndSync() (*ScanResult, error) {
	if err := os.MkdirAll(fs.shareDir, 0755); err != nil {
		middleware.Logger.Error("failed to create share directory", zap.Error(err))
		return nil, err
	}

	middleware.Logger.Info("starting file scan", zap.String("dir", fs.shareDir))

	result := &ScanResult{
		Scanned:        0,
		Inserted:       0,
		FoldersCreated: 0,
		Errors:         0,
	}

	// 用于缓存已创建的文件夹路径到ID的映射
	folderCache := make(map[string]int64)

	err := filepath.Walk(fs.shareDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			middleware.Logger.Warn("error accessing path",
				zap.String("path", path),
				zap.Error(err),
			)
			result.Errors++
			return nil
		}

		relPath, err := filepath.Rel(fs.shareDir, path)
		if err != nil {
			return nil
		}

		// 跳过根目录
		if relPath == "." {
			return nil
		}

		// 处理文件夹
		if info.IsDir() {
			folderID, err := fs.getOrCreateFolder(relPath, folderCache)
			if err != nil {
				middleware.Logger.Warn("error creating folder",
					zap.String("path", relPath),
					zap.Error(err),
				)
				result.Errors++
			} else if folderID > 0 {
				result.FoldersCreated++
				middleware.Logger.Info("folder created",
					zap.String("path", relPath),
					zap.Int64("id", folderID),
				)
			}
			return nil
		}

		// 处理文件
		result.Scanned++

		// 使用路径生成 UUID
		uuidStr := generateUUIDFromPath(relPath)

		exists, err := fs.repo.FileExists(uuidStr)
		if err != nil {
			middleware.Logger.Warn("error checking file existence",
				zap.String("path", relPath),
				zap.Error(err),
			)
			result.Errors++
			return nil
		}

		if !exists {
			ext := filepath.Ext(info.Name())
			mimeType := DetectMimeType(ext)

			// 获取文件所在文件夹的ID
			var folderID *int64
			dirPath := filepath.Dir(relPath)
			if dirPath != "." && dirPath != "/" {
				if id, ok := folderCache[dirPath]; ok {
					folderID = &id
				}
			}

			record := &model.FileRecord{
				FileUUID:     uuidStr,
				RelativePath: relPath,
				MimeType:     mimeType,
				OriginalName: info.Name(),
				Size:         info.Size(),
				Code:         "", // 扫描的文件没有关联编码
				FolderID:     folderID,
			}

			if err := fs.repo.InsertFile(record); err != nil {
				middleware.Logger.Warn("error inserting file record",
					zap.String("path", relPath),
					zap.Error(err),
				)
				result.Errors++
				return nil
			}
			result.Inserted++
			middleware.Logger.Info("file scanned and added",
				zap.String("path", relPath),
				zap.String("uuid", uuidStr),
			)
		}

		return nil
	})

	if err != nil {
		middleware.Logger.Error("file scan error", zap.Error(err))
		return result, err
	}

	middleware.Logger.Info("file scan completed",
		zap.Int("scanned", result.Scanned),
		zap.Int("inserted", result.Inserted),
		zap.Int("folders_created", result.FoldersCreated),
		zap.Int("errors", result.Errors),
	)

	return result, nil
}

// getOrCreateFolder 获取或创建文件夹
func (fs *FileScanner) getOrCreateFolder(relPath string, cache map[string]int64) (int64, error) {
	// 检查缓存
	if _, ok := cache[relPath]; ok {
		return 0, nil // 已存在，返回0表示未创建新文件夹
	}

	// 获取文件夹名称
	name := filepath.Base(relPath)

	// 获取父文件夹ID
	var parentID *int64
	dirPath := filepath.Dir(relPath)
	if dirPath != "." && dirPath != "/" && dirPath != relPath {
		if id, ok := cache[dirPath]; ok {
			parentID = &id
		}
	}

	// 创建文件夹记录
	folder := &model.Folder{
		Name:     name,
		ParentID: parentID,
		Code:     "",
		Path:     relPath,
	}

	if err := fs.repo.InsertFolder(folder); err != nil {
		return 0, err
	}

	// 缓存文件夹ID
	cache[relPath] = folder.ID

	return folder.ID, nil
}

// ScanResult 扫描结果
type ScanResult struct {
	Scanned        int `json:"scanned"`
	Inserted       int `json:"inserted"`
	FoldersCreated int `json:"folders_created"`
	Errors         int `json:"errors"`
}

func generateUUIDFromPath(path string) string {
	normalized := strings.ReplaceAll(path, string(os.PathSeparator), "/")
	uid := uuid.NewV5(uuid.NamespaceOID, normalized)
	return uid.String()
}

// StartFileScanner 启动文件扫描（兼容旧接口）
func StartFileScanner(repo repository.Repository, shareDir string) (*ScanResult, error) {
	scanner := NewFileScanner(repo, shareDir)
	return scanner.ScanAndSync()
}
