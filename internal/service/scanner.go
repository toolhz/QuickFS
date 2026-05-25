package service

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gofrs/uuid"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/database"
	"quickfs/internal/middleware"
	"quickfs/internal/model"
)

type FileScanner struct {
	shareDir string
}

func NewFileScanner(shareDir string) *FileScanner {
	return &FileScanner{shareDir: shareDir}
}

func (fs *FileScanner) ScanAndSync() error {
	if err := os.MkdirAll(fs.shareDir, 0755); err != nil {
		middleware.Logger.Error("failed to create share directory", zap.Error(err))
		return err
	}

	middleware.Logger.Info("starting file scan", zap.String("dir", fs.shareDir))

	var scannedCount, insertedCount int

	err := filepath.Walk(fs.shareDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			middleware.Logger.Warn("error accessing path",
				zap.String("path", path),
				zap.Error(err),
			)
			return nil
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(fs.shareDir, path)
		if err != nil {
			return nil
		}

		scannedCount++

		uuidStr := generateUUIDFromPath(relPath)

		exists, err := database.FileExists(uuidStr)
		if err != nil {
			middleware.Logger.Warn("error checking file existence",
				zap.String("path", relPath),
				zap.Error(err),
			)
			return nil
		}

		if !exists {
			ext := filepath.Ext(info.Name())
			mimeType := DetectMimeType(ext, nil)

			record := &model.FileRecord{
				FileUUID:     uuidStr,
				RelativePath: relPath,
				MimeType:     mimeType,
			}

			if err := database.InsertFile(record); err != nil {
				middleware.Logger.Warn("error inserting file record",
					zap.String("path", relPath),
					zap.Error(err),
				)
				return nil
			}
			insertedCount++
		}

		return nil
	})

	if err != nil {
		middleware.Logger.Error("file scan error", zap.Error(err))
		return err
	}

	middleware.Logger.Info("file scan completed",
		zap.Int("scanned", scannedCount),
		zap.Int("inserted", insertedCount),
	)

	return nil
}

func generateUUIDFromPath(path string) string {
	normalized := strings.ReplaceAll(path, string(os.PathSeparator), "/")
	uid := uuid.NewV5(uuid.NamespaceOID, normalized)
	return uid.String()
}

func StartFileScanner(cfg *config.ShareConfig) error {
	scanner := NewFileScanner(cfg.Dir)
	return scanner.ScanAndSync()
}
