package repository

import (
	"time"

	"quickfs/internal/model"
)

// FileRepository 文件仓储接口
type FileRepository interface {
	// 文件操作
	InsertFile(file *model.FileRecord) error
	GetFileByUUID(uuid string) (*model.FileRecord, error)
	GetFilesByCode(code string) ([]model.FileRecord, error)
	GetFilesByFolder(folderID int64) ([]model.FileRecord, error)
	DeleteFile(uuid string) error
	FileExists(uuid string) (bool, error)
	ListFiles(limit, offset int) ([]model.FileRecord, error)
	ListFilesWithSearch(search string, limit, offset int) ([]model.FileRecord, int64, error)
	ListFilesByFolder(folderID int64, limit, offset int, search string) ([]model.FileRecord, int64, error)
	GetRecentFiles(limit int) ([]RecentFileInfo, error)
}

// FolderRepository 文件夹仓储接口
type FolderRepository interface {
	InsertFolder(folder *model.Folder) error
	GetFolderByID(id int64) (*model.Folder, error)
	GetFoldersByParent(parentID *int64) ([]model.Folder, error)
	GetFoldersByCode(code string) ([]model.Folder, error)
	UpdateFolder(folder *model.Folder) error
	DeleteFolder(id int64) error
	ListAllFolders() ([]model.Folder, error)
}

// TokenRepository Token仓储接口
type TokenRepository interface {
	InsertToken(token *model.Token) error
	GetTokenByToken(tokenStr string) (*model.Token, error)
	GetTokenByID(id int64) (*model.Token, error)
	ListTokens() ([]model.Token, error)
	UpdateToken(token *model.Token) error
	DeleteToken(id int64) error
	ValidateToken(tokenStr string) (bool, error)
}

// UserRepository 用户仓储接口
type UserRepository interface {
	InsertUser(user *model.User) error
	GetUserByID(id int64) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(id int64) error
	ListUsers() ([]model.User, error)
}

// SessionRepository 会话仓储接口
type SessionRepository interface {
	InsertSession(session *model.Session) error
	GetSessionByID(sessionID string) (*model.Session, error)
	DeleteSession(sessionID string) error
	DeleteExpiredSessions() error
	UpdateSessionExpiry(sessionID string, expiresAt time.Time) error
}

// Repository 统一仓储接口
type Repository interface {
	FileRepository
	FolderRepository
	TokenRepository
	UserRepository
	SessionRepository
	Close() error
	Ping() error
}
