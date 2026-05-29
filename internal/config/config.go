package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Share    ShareConfig
	Log      LogConfig
	Auth     AuthConfig
	App      AppConfig
}

type ServerConfig struct {
	Host string
	Port int
}

type DatabaseConfig struct {
	Type            string // sqlite, postgres, mysql
	Path            string // for sqlite
	Host            string // for postgres/mysql
	Port            int    // for postgres/mysql
	User            string // for postgres/mysql
	Password        string // for postgres/mysql
	DBName          string // for postgres/mysql
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type ShareConfig struct {
	Dir string
}

type LogConfig struct {
	Level      string
	OutputPath string
	Encoder    string
	Caller     bool
	MaxSize    int
	MaxAge     int
	MaxBackups int
	Compress   bool
}

type AuthConfig struct {
	Tokens       []string // 预配置的 Token 列表
	RequireToken bool     // 是否要求 Token 验证
}

type AppConfig struct {
	BaseURL string // 应用基础 URL，用于生成访问链接
}

var AppCfg *Config

func Load(configPath string, shareDir string) error {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("toml")

	if shareDir != "" {
		viper.Set("share.dir", shareDir)
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	AppCfg = &Config{
		Server: ServerConfig{
			Host: viper.GetString("server.host"),
			Port: viper.GetInt("server.port"),
		},
		Database: DatabaseConfig{
			Type:            viper.GetString("database.type"),
			Path:            viper.GetString("database.path"),
			Host:            viper.GetString("database.host"),
			Port:            viper.GetInt("database.port"),
			User:            viper.GetString("database.user"),
			Password:        viper.GetString("database.password"),
			DBName:          viper.GetString("database.dbname"),
			MaxOpenConns:    viper.GetInt("database.max_open_conns"),
			MaxIdleConns:    viper.GetInt("database.max_idle_conns"),
			ConnMaxLifetime: viper.GetDuration("database.conn_max_lifetime"),
		},
		Share: ShareConfig{
			Dir: viper.GetString("share.dir"),
		},
		Log: LogConfig{
			Level:      viper.GetString("log.level"),
			OutputPath: viper.GetString("log.output_path"),
			Encoder:    viper.GetString("log.encoder"),
			Caller:     viper.GetBool("log.caller"),
			MaxSize:    viper.GetInt("log.max_size"),
			MaxAge:     viper.GetInt("log.max_age"),
			MaxBackups: viper.GetInt("log.max_backups"),
			Compress:   viper.GetBool("log.compress"),
		},
		Auth: AuthConfig{
			Tokens:       viper.GetStringSlice("auth.tokens"),
			RequireToken: viper.GetBool("auth.require_token"),
		},
		App: AppConfig{
			BaseURL: viper.GetString("app.base_url"),
		},
	}

	// 设置默认值
	if AppCfg.Database.Type == "" {
		AppCfg.Database.Type = "sqlite"
	}
	if AppCfg.Auth.RequireToken == false && len(AppCfg.Auth.Tokens) == 0 {
		// 如果没有配置 token，默认不要求验证（开发模式）
		AppCfg.Auth.RequireToken = false
	}

	if err := Validate(); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	return nil
}

func Validate() error {
	if AppCfg.Share.Dir == "" {
		return fmt.Errorf("share.dir is required")
	}

	// 检查存储目录是否存在，不存在则创建
	if _, err := os.Stat(AppCfg.Share.Dir); os.IsNotExist(err) {
		if err := os.MkdirAll(AppCfg.Share.Dir, 0755); err != nil {
			return fmt.Errorf("failed to create share.dir: %w", err)
		}
	}

	info, err := os.Stat(AppCfg.Share.Dir)
	if err != nil {
		return fmt.Errorf("share.dir is not accessible: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("share.dir must be a directory: %s", AppCfg.Share.Dir)
	}

	if err := checkWritable(AppCfg.Share.Dir); err != nil {
		return fmt.Errorf("share.dir is not writable: %w", err)
	}

	// 验证数据库配置
	if AppCfg.Database.Type == "sqlite" {
		if AppCfg.Database.Path == "" {
			AppCfg.Database.Path = "./data/quickfs.db"
		}
		dbDir := getDir(AppCfg.Database.Path)
		if dbDir != "" {
			if err := os.MkdirAll(dbDir, 0755); err != nil {
				return fmt.Errorf("database directory is not writable: %s", dbDir)
			}
		}
	}

	if AppCfg.Server.Port < 1 || AppCfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server.port: %d (must be 1-65535)", AppCfg.Server.Port)
	}

	return nil
}

func getDir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return ""
}

func checkReadable(dir string) error {
	f, err := os.OpenFile(dir, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	f.Close()
	return nil
}

func checkWritable(dir string) error {
	testFile := dir + string(os.PathSeparator) + ".write_test"
	f, err := os.Create(testFile)
	if err != nil {
		return err
	}
	f.Close()
	os.Remove(testFile)
	return nil
}

func GetAddress() string {
	return fmt.Sprintf("%s:%d", AppCfg.Server.Host, AppCfg.Server.Port)
}

// GetBaseURL 获取基础 URL
func GetBaseURL() string {
	if AppCfg.App.BaseURL != "" {
		return strings.TrimRight(AppCfg.App.BaseURL, "/")
	}
	// 使用 localhost 而不是 0.0.0.0，因为 0.0.0.0 在浏览器中无法访问
	host := AppCfg.Server.Host
	if host == "0.0.0.0" {
		host = "localhost"
	}
	return fmt.Sprintf("http://%s:%d", host, AppCfg.Server.Port)
}
