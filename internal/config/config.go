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
}

type ServerConfig struct {
	Host string
	Port int
}

type DatabaseConfig struct {
	Path            string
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
			Path:            viper.GetString("database.path"),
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

	info, err := os.Stat(AppCfg.Share.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("share.dir does not exist: %s", AppCfg.Share.Dir)
		}
		return fmt.Errorf("share.dir is not accessible: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("share.dir must be a directory: %s", AppCfg.Share.Dir)
	}

	if err := checkReadable(AppCfg.Share.Dir); err != nil {
		return fmt.Errorf("share.dir is not readable: %w", err)
	}

	dbDir := ""
	if AppCfg.Database.Path != "" {
		dbDir = getDir(AppCfg.Database.Path)
	}
	if dbDir != "" {
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return fmt.Errorf("database directory is not writable: %s", dbDir)
		}
		testFile := dbDir + string(os.PathSeparator) + ".write_test"
		f, err := os.Create(testFile)
		if err != nil {
			return fmt.Errorf("database directory is not writable: %s", dbDir)
		}
		f.Close()
		os.Remove(testFile)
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

func GetAddress() string {
	return fmt.Sprintf("%s:%d", AppCfg.Server.Host, AppCfg.Server.Port)
}
