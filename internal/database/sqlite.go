package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"quickfs/internal/config"
	"quickfs/internal/model"
)

var DB *sql.DB

func InitDB(cfg *config.DatabaseConfig) error {
	dir := filepath.Dir(cfg.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var err error
	DB, err = sql.Open("sqlite", cfg.Path)
	if err != nil {
		return err
	}

	maxOpenConns := cfg.MaxOpenConns
	if maxOpenConns <= 0 {
		maxOpenConns = 5
	}
	DB.SetMaxOpenConns(maxOpenConns)

	maxIdleConns := cfg.MaxIdleConns
	if maxIdleConns <= 0 {
		maxIdleConns = 2
	}
	DB.SetMaxIdleConns(maxIdleConns)

	connMaxLifetime := cfg.ConnMaxLifetime
	if connMaxLifetime <= 0 {
		connMaxLifetime = time.Hour
	}
	DB.SetConnMaxLifetime(connMaxLifetime)

	if err = DB.Ping(); err != nil {
		return err
	}

	if err = createTables(); err != nil {
		return err
	}

	return nil
}

func createTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		file_uuid TEXT NOT NULL UNIQUE,
		relative_path TEXT NOT NULL,
		mime_type TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_file_uuid (file_uuid),
		INDEX idx_relative_path (relative_path)
	);
	`
	_, err := DB.Exec(query)
	return err
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

func GetFilesByDir(dir string) ([]model.FileRecord, error) {
	pattern := dir + "/%"
	query := `SELECT id, file_uuid, relative_path, mime_type, created_at FROM files WHERE relative_path LIKE ?`
	rows, err := DB.Query(query, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []model.FileRecord
	for rows.Next() {
		var f model.FileRecord
		if err := rows.Scan(&f.ID, &f.FileUUID, &f.RelativePath, &f.MimeType, &f.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func GetFileByUUID(uuid string) (*model.FileRecord, error) {
	query := `SELECT id, file_uuid, relative_path, mime_type, created_at FROM files WHERE file_uuid = ?`
	row := DB.QueryRow(query, uuid)

	var f model.FileRecord
	err := row.Scan(&f.ID, &f.FileUUID, &f.RelativePath, &f.MimeType, &f.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func InsertFile(file *model.FileRecord) error {
	query := `INSERT INTO files (file_uuid, relative_path, mime_type, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)`
	_, err := DB.Exec(query, file.FileUUID, file.RelativePath, file.MimeType)
	return err
}

func DeleteFile(uuid string) error {
	query := `DELETE FROM files WHERE file_uuid = ?`
	_, err := DB.Exec(query, uuid)
	return err
}

func FileExists(uuid string) (bool, error) {
	query := `SELECT COUNT(*) FROM files WHERE file_uuid = ?`
	var count int
	err := DB.QueryRow(query, uuid).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
