package repository

import (
	"crypto/rand"
	"database/sql"
	"math/big"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"

	"quickfs/internal/model"
)

// generateRandomPassword 生成指定长度的随机密码
func generateRandomPassword(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		result[i] = chars[n.Int64()]
	}
	return string(result)
}

// SQLiteRepository SQLite 实现
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository 创建 SQLite 仓储
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, string, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, "", err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, "", err
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.initTables(); err != nil {
		return nil, "", err
	}

	adminPassword, err := repo.createDefaultAdmin()
	if err != nil {
		return nil, "", err
	}

	return repo, adminPassword, nil
}

// initTables 初始化数据库表
func (r *SQLiteRepository) initTables() error {
	// 文件记录表
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_uuid TEXT NOT NULL UNIQUE,
			relative_path TEXT NOT NULL,
			mime_type TEXT NOT NULL,
			code TEXT NOT NULL,
			original_name TEXT NOT NULL,
			size INTEGER NOT NULL DEFAULT 0,
			folder_id INTEGER,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// 文件夹表
	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS folders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			parent_id INTEGER,
			code TEXT,
			path TEXT NOT NULL UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (parent_id) REFERENCES folders(id)
		)
	`)
	if err != nil {
		return err
	}

	// 用户表
	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL,
			is_admin INTEGER DEFAULT 0,
			is_active INTEGER DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// 会话表
	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			username TEXT NOT NULL,
			is_admin INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return err
	}

	// API Token表
	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS api_tokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			token TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			is_active INTEGER DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

// createDefaultAdmin 创建/更新默认管理员账户
func (r *SQLiteRepository) createDefaultAdmin() (string, error) {
	// 生成12位随机密码
	randomPassword := generateRandomPassword(12)
	
	// 生成 bcrypt hash
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	// 检查 admin 用户是否已存在
	var id int64
	err = r.db.QueryRow("SELECT id FROM users WHERE username = ?", "admin").Scan(&id)
	
	var passwordToReturn string
	if err == nil {
		// admin 用户已存在，我们不修改密码，返回空字符串表示不需要输出
		return "", nil
	} else {
		// admin 用户不存在，创建新的
		_, err = r.db.Exec(
			"INSERT INTO users (username, password, is_admin, is_active) VALUES (?, ?, 1, 1)",
			"admin", string(hashedPassword),
		)
		if err != nil {
			return "", err
		}
		passwordToReturn = randomPassword
	}

	return passwordToReturn, nil
}

// Close 关闭数据库连接
func (r *SQLiteRepository) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// InsertFile 插入文件记录
func (r *SQLiteRepository) InsertFile(file *model.FileRecord) error {
	_, err := r.db.Exec(
		"INSERT INTO files (file_uuid, relative_path, mime_type, code, original_name, size, folder_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
		file.FileUUID, file.RelativePath, file.MimeType, file.Code, file.OriginalName, file.Size, file.FolderID,
	)
	return err
}

// GetFileByUUID 根据UUID获取文件
func (r *SQLiteRepository) GetFileByUUID(uuid string) (*model.FileRecord, error) {
	var file model.FileRecord
	err := r.db.QueryRow(
		"SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at FROM files WHERE file_uuid = ?",
		uuid,
	).Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &file, nil
}

// GetFilesByCode 根据编码获取文件列表
func (r *SQLiteRepository) GetFilesByCode(code string) ([]model.FileRecord, error) {
	rows, err := r.db.Query(
		"SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at FROM files WHERE code = ? ORDER BY created_at DESC",
		code,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// GetFilesByFolder 根据文件夹获取文件
func (r *SQLiteRepository) GetFilesByFolder(folderID int64) ([]model.FileRecord, error) {
	rows, err := r.db.Query(
		"SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at FROM files WHERE folder_id = ? ORDER BY created_at DESC",
		folderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// ListFiles 列出所有文件
func (r *SQLiteRepository) ListFiles(limit, offset int) ([]model.FileRecord, error) {
	rows, err := r.db.Query(
		"SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at FROM files ORDER BY created_at DESC LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// RecentFileInfo 最近文件信息（包含文件系统的修改时间）
type RecentFileInfo struct {
	model.FileRecord
	ModifiedAt time.Time // 文件系统的最后修改时间
}

// GetRecentFiles 获取最近修改的文件
func (r *SQLiteRepository) GetRecentFiles(limit int) ([]RecentFileInfo, error) {
	rows, err := r.db.Query(
		"SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at FROM files ORDER BY created_at DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []RecentFileInfo
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, RecentFileInfo{FileRecord: file})
	}
	return files, nil
}

// ListFilesWithSearch 搜索文件并分页
func (r *SQLiteRepository) ListFilesWithSearch(search string, limit, offset int) ([]model.FileRecord, int64, error) {
	var query string
	var args []interface{}

	if search != "" {
		query = `
			SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at 
			FROM files 
			WHERE original_name LIKE ? OR code LIKE ?
			ORDER BY created_at DESC 
			LIMIT ? OFFSET ?
		`
		args = []interface{}{"%" + search + "%", "%" + search + "%", limit, offset}
	} else {
		query = `
			SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at 
			FROM files 
			ORDER BY created_at DESC 
			LIMIT ? OFFSET ?
		`
		args = []interface{}{limit, offset}
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, 0, err
		}
		files = append(files, file)
	}

	var total int64
	if search != "" {
		err = r.db.QueryRow("SELECT COUNT(*) FROM files WHERE original_name LIKE ? OR code LIKE ?", "%"+search+"%", "%"+search+"%").Scan(&total)
	} else {
		err = r.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&total)
	}
	if err != nil {
		return files, 0, err
	}

	return files, total, nil
}

// ListFilesByFolder 根据文件夹ID获取文件并分页
func (r *SQLiteRepository) ListFilesByFolder(folderID int64, limit, offset int, search string) ([]model.FileRecord, int64, error) {
	var query string
	var args []interface{}

	if search != "" {
		query = `
			SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at 
			FROM files 
			WHERE folder_id = ? AND (original_name LIKE ? OR code LIKE ?)
			ORDER BY created_at DESC 
			LIMIT ? OFFSET ?
		`
		args = []interface{}{folderID, "%" + search + "%", "%" + search + "%", limit, offset}
	} else {
		query = `
			SELECT id, file_uuid, relative_path, mime_type, code, original_name, size, folder_id, created_at 
			FROM files 
			WHERE folder_id = ?
			ORDER BY created_at DESC 
			LIMIT ? OFFSET ?
		`
		args = []interface{}{folderID, limit, offset}
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var file model.FileRecord
		if err := rows.Scan(&file.ID, &file.FileUUID, &file.RelativePath, &file.MimeType, &file.Code, &file.OriginalName, &file.Size, &file.FolderID, &file.CreatedAt); err != nil {
			return nil, 0, err
		}
		files = append(files, file)
	}

	var total int64
	if search != "" {
		err = r.db.QueryRow("SELECT COUNT(*) FROM files WHERE folder_id = ? AND (original_name LIKE ? OR code LIKE ?)", folderID, "%"+search+"%", "%"+search+"%").Scan(&total)
	} else {
		err = r.db.QueryRow("SELECT COUNT(*) FROM files WHERE folder_id = ?", folderID).Scan(&total)
	}
	if err != nil {
		return files, 0, err
	}

	return files, total, nil
}

// DeleteFile 删除文件
func (r *SQLiteRepository) DeleteFile(uuid string) error {
	_, err := r.db.Exec("DELETE FROM files WHERE file_uuid = ?", uuid)
	return err
}

// ValidateToken 验证API Token
func (r *SQLiteRepository) ValidateToken(token string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM api_tokens WHERE token = ? AND is_active = 1", token).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// InsertFolder 插入文件夹
func (r *SQLiteRepository) InsertFolder(folder *model.Folder) error {
	result, err := r.db.Exec(
		"INSERT INTO folders (name, parent_id, code, path) VALUES (?, ?, ?, ?)",
		folder.Name, folder.ParentID, folder.Code, folder.Path,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	folder.ID = id
	return nil
}

// GetFolderByID 根据ID获取文件夹
func (r *SQLiteRepository) GetFolderByID(id int64) (*model.Folder, error) {
	var folder model.Folder
	err := r.db.QueryRow(
		"SELECT id, name, parent_id, code, path, created_at FROM folders WHERE id = ?",
		id,
	).Scan(&folder.ID, &folder.Name, &folder.ParentID, &folder.Code, &folder.Path, &folder.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &folder, nil
}

// GetFoldersByParent 获取父文件夹下的子文件夹
func (r *SQLiteRepository) GetFoldersByParent(parentID *int64) ([]model.Folder, error) {
	var rows *sql.Rows
	var err error
	if parentID == nil {
		rows, err = r.db.Query("SELECT id, name, parent_id, code, path, created_at FROM folders WHERE parent_id IS NULL ORDER BY name")
	} else {
		rows, err = r.db.Query("SELECT id, name, parent_id, code, path, created_at FROM folders WHERE parent_id = ? ORDER BY name", *parentID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []model.Folder
	for rows.Next() {
		var folder model.Folder
		if err := rows.Scan(&folder.ID, &folder.Name, &folder.ParentID, &folder.Code, &folder.Path, &folder.CreatedAt); err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}
	return folders, nil
}

// ListAllFolders 列出所有文件夹
func (r *SQLiteRepository) ListAllFolders() ([]model.Folder, error) {
	rows, err := r.db.Query("SELECT id, name, parent_id, code, path, created_at FROM folders ORDER BY path")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []model.Folder
	for rows.Next() {
		var folder model.Folder
		if err := rows.Scan(&folder.ID, &folder.Name, &folder.ParentID, &folder.Code, &folder.Path, &folder.CreatedAt); err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}
	return folders, nil
}

// DeleteFolder 删除文件夹
func (r *SQLiteRepository) DeleteFolder(id int64) error {
	_, err := r.db.Exec("DELETE FROM folders WHERE id = ?", id)
	return err
}

// GetUserByUsername 根据用户名获取用户
func (r *SQLiteRepository) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.QueryRow(
		"SELECT id, username, password, is_admin, is_active, created_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.IsActive, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByID 根据ID获取用户
func (r *SQLiteRepository) GetUserByID(id int64) (*model.User, error) {
	var user model.User
	err := r.db.QueryRow(
		"SELECT id, username, password, is_admin, is_active, created_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.IsActive, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// ListUsers 列出所有用户
func (r *SQLiteRepository) ListUsers() ([]model.User, error) {
	rows, err := r.db.Query("SELECT id, username, password, is_admin, is_active, created_at FROM users ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.IsActive, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// UpdateUser 更新用户
func (r *SQLiteRepository) UpdateUser(user *model.User) error {
	_, err := r.db.Exec(
		"UPDATE users SET username = ?, password = ?, is_admin = ?, is_active = ? WHERE id = ?",
		user.Username, user.Password, user.IsAdmin, user.IsActive, user.ID,
	)
	return err
}

// InsertSession 插入会话
func (r *SQLiteRepository) InsertSession(session *model.Session) error {
	_, err := r.db.Exec(
		"INSERT INTO sessions (id, user_id, username, is_admin, expires_at) VALUES (?, ?, ?, ?, ?)",
		session.ID, session.UserID, session.Username, session.IsAdmin, session.ExpiresAt,
	)
	return err
}

// GetSessionByID 根据ID获取会话
func (r *SQLiteRepository) GetSessionByID(id string) (*model.Session, error) {
	var session model.Session
	err := r.db.QueryRow(
		"SELECT id, user_id, username, is_admin, created_at, expires_at FROM sessions WHERE id = ?",
		id,
	).Scan(&session.ID, &session.UserID, &session.Username, &session.IsAdmin, &session.CreatedAt, &session.ExpiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

// DeleteSession 删除会话
func (r *SQLiteRepository) DeleteSession(id string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}

// DeleteExpiredSessions 删除过期会话
func (r *SQLiteRepository) DeleteExpiredSessions() error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
	return err
}

// UpdateSessionExpiry 更新会话过期时间
func (r *SQLiteRepository) UpdateSessionExpiry(sessionID string, expiresAt time.Time) error {
	_, err := r.db.Exec("UPDATE sessions SET expires_at = ? WHERE id = ?", expiresAt, sessionID)
	return err
}

// FileExists 检查文件是否存在
func (r *SQLiteRepository) FileExists(uuid string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM files WHERE file_uuid = ?", uuid).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetFoldersByCode 根据编码获取文件夹
func (r *SQLiteRepository) GetFoldersByCode(code string) ([]model.Folder, error) {
	rows, err := r.db.Query(
		"SELECT id, name, parent_id, code, path, created_at FROM folders WHERE code = ? ORDER BY name",
		code,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []model.Folder
	for rows.Next() {
		var folder model.Folder
		if err := rows.Scan(&folder.ID, &folder.Name, &folder.ParentID, &folder.Code, &folder.Path, &folder.CreatedAt); err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}
	return folders, nil
}

// UpdateFolder 更新文件夹
func (r *SQLiteRepository) UpdateFolder(folder *model.Folder) error {
	_, err := r.db.Exec(
		"UPDATE folders SET name = ?, parent_id = ?, code = ?, path = ? WHERE id = ?",
		folder.Name, folder.ParentID, folder.Code, folder.Path, folder.ID,
	)
	return err
}

// InsertToken 插入Token
func (r *SQLiteRepository) InsertToken(token *model.Token) error {
	result, err := r.db.Exec(
		"INSERT INTO api_tokens (token, name, is_active) VALUES (?, ?, ?)",
		token.Token, token.Name, token.IsActive,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	token.ID = id
	return nil
}

// GetTokenByToken 根据Token字符串获取Token
func (r *SQLiteRepository) GetTokenByToken(tokenStr string) (*model.Token, error) {
	var token model.Token
	err := r.db.QueryRow(
		"SELECT id, token, name, is_active, created_at FROM api_tokens WHERE token = ?",
		tokenStr,
	).Scan(&token.ID, &token.Token, &token.Name, &token.IsActive, &token.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

// GetTokenByID 根据ID获取Token
func (r *SQLiteRepository) GetTokenByID(id int64) (*model.Token, error) {
	var token model.Token
	err := r.db.QueryRow(
		"SELECT id, token, name, is_active, created_at FROM api_tokens WHERE id = ?",
		id,
	).Scan(&token.ID, &token.Token, &token.Name, &token.IsActive, &token.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

// ListTokens 列出所有Token
func (r *SQLiteRepository) ListTokens() ([]model.Token, error) {
	rows, err := r.db.Query("SELECT id, token, name, is_active, created_at FROM api_tokens ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []model.Token
	for rows.Next() {
		var token model.Token
		if err := rows.Scan(&token.ID, &token.Token, &token.Name, &token.IsActive, &token.CreatedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}

// UpdateToken 更新Token
func (r *SQLiteRepository) UpdateToken(token *model.Token) error {
	_, err := r.db.Exec(
		"UPDATE api_tokens SET token = ?, name = ?, is_active = ? WHERE id = ?",
		token.Token, token.Name, token.IsActive, token.ID,
	)
	return err
}

// DeleteToken 删除Token
func (r *SQLiteRepository) DeleteToken(id int64) error {
	_, err := r.db.Exec("DELETE FROM api_tokens WHERE id = ?", id)
	return err
}

// InsertUser 插入用户
func (r *SQLiteRepository) InsertUser(user *model.User) error {
	result, err := r.db.Exec(
		"INSERT INTO users (username, password, is_admin, is_active) VALUES (?, ?, ?, ?)",
		user.Username, user.Password, user.IsAdmin, user.IsActive,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

// DeleteUser 删除用户
func (r *SQLiteRepository) DeleteUser(id int64) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// Ping Ping数据库
func (r *SQLiteRepository) Ping() error {
	return r.db.Ping()
}
