package service

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/gofrs/uuid"
	"go.uber.org/zap"

	"quickfs/internal/database"
	"quickfs/internal/middleware"
	"quickfs/internal/model"
)

type FileWatcher struct {
	watcher   *fsnotify.Watcher
	shareDir  string
	stopChan  chan struct{}
	wg        sync.WaitGroup
}

var (
	watcherInstance *FileWatcher
	watcherOnce     sync.Once
)

func NewFileWatcher(shareDir string) *FileWatcher {
	return &FileWatcher{
		shareDir: shareDir,
		stopChan: make(chan struct{}),
	}
}

func StartFileWatcher(shareDir string) error {
	var err error
	watcherOnce.Do(func() {
		watcherInstance = NewFileWatcher(shareDir)
		err = watcherInstance.Start()
	})
	return err
}

func (fw *FileWatcher) Start() error {
	var err error
	fw.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	fw.wg.Add(1)
	go fw.watchLoop()

	if err := fw.watcher.Add(fw.shareDir); err != nil {
		return err
	}

	middleware.Logger.Info("file watcher started",
		zap.String("dir", fw.shareDir),
	)

	return nil
}

func (fw *FileWatcher) watchLoop() {
	defer fw.wg.Done()

	for {
		select {
		case event, ok := <-fw.watcher.Events:
			if !ok {
				return
			}
			fw.handleEvent(event)
		case err, ok := <-fw.watcher.Errors:
			if !ok {
				return
			}
			middleware.Logger.Warn("fsnotify error", zap.Error(err))
		case <-fw.stopChan:
			return
		}
	}
}

func (fw *FileWatcher) handleEvent(event fsnotify.Event) {
	middleware.Logger.Debug("file event",
		zap.String("path", event.Name),
		zap.String("op", event.Op.String()),
	)

	switch {
	case event.Op&fsnotify.Create == fsnotify.Create:
		fw.onCreate(event.Name)
	case event.Op&fsnotify.Remove == fsnotify.Remove:
		fw.onRemove(event.Name)
	case event.Op&fsnotify.Rename == fsnotify.Rename:
		fw.onRemove(event.Name)
	case event.Op&fsnotify.Write == fsnotify.Write:
		fw.onWrite(event.Name)
	}
}

func (fw *FileWatcher) onCreate(path string) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	if info.IsDir() {
		fw.watcher.Add(path)
		return
	}

	fw.syncFile(path)
}

func (fw *FileWatcher) onRemove(path string) {
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		fw.watcher.Remove(path)
	}

	relPath, err := filepath.Rel(fw.shareDir, path)
	if err != nil {
		return
	}

	uuidStr := generateUUIDFromPath(relPath)

	if err := database.DeleteFile(uuidStr); err != nil {
		middleware.Logger.Warn("failed to delete file from db",
			zap.String("path", relPath),
			zap.Error(err),
		)
	} else {
		middleware.Logger.Info("file removed from db",
			zap.String("path", relPath),
		)
	}
}

func (fw *FileWatcher) onWrite(path string) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}

	relPath, err := filepath.Rel(fw.shareDir, path)
	if err != nil {
		return
	}

	uuidStr := generateUUIDFromPath(relPath)

	exists, _ := database.FileExists(uuidStr)
	if !exists {
		fw.syncFile(path)
	}
}

func (fw *FileWatcher) syncFile(path string) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}

	relPath, err := filepath.Rel(fw.shareDir, path)
	if err != nil {
		return
	}

	uuidStr := generateUUIDFromPath(relPath)

	exists, err := database.FileExists(uuidStr)
	if err != nil {
		middleware.Logger.Warn("error checking file existence",
			zap.String("path", relPath),
			zap.Error(err),
		)
		return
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
			return
		}

		middleware.Logger.Info("file added via watcher",
			zap.String("path", relPath),
			zap.String("uuid", uuidStr),
		)
	}
}

func StopFileWatcher() {
	if watcherInstance != nil {
		close(watcherInstance.stopChan)
		watcherInstance.wg.Wait()
		if watcherInstance.watcher != nil {
			watcherInstance.watcher.Close()
		}
	}
}
