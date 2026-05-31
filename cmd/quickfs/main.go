package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/handler"
	"quickfs/internal/middleware"
	"quickfs/internal/repository"
	"quickfs/internal/service"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "configs/config.toml", "path to config file")
	shareDir := flag.String("storage", "", "storage directory (will be created if not exists)")
	flag.Parse()

	// 加载配置
	if err := config.Load(*configPath, *shareDir); err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := middleware.InitLogger(&config.AppCfg.Log); err != nil {
		fmt.Printf("failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer middleware.Sync()

	middleware.Logger.Info("starting quickfs service",
		zap.String("address", config.GetAddress()),
		zap.String("storage", config.AppCfg.Share.Dir),
	)

	// 初始化数据库仓储
	repo, adminPassword, err := repository.NewSQLiteRepository(config.AppCfg.Database.Path)
	if err != nil {
		middleware.Logger.Error("failed to init database", zap.Error(err))
		os.Exit(1)
	}
	defer repo.Close()

	// 启动时自动扫描文件目录
	middleware.Logger.Info("starting initial file scan")
	if result, err := service.StartFileScanner(repo, config.AppCfg.Share.Dir); err != nil {
		middleware.Logger.Error("initial file scan failed", zap.Error(err))
	} else {
		middleware.Logger.Info("initial file scan completed",
			zap.Int("scanned", result.Scanned),
			zap.Int("inserted", result.Inserted),
			zap.Int("errors", result.Errors),
		)
	}

	// 如果是新创建的 admin 用户，输出初始密码
	if adminPassword != "" {
		middleware.Logger.Info("default admin user created",
			zap.String("username", "admin"),
			zap.String("password", adminPassword),
		)
	}

	// 初始化 Token 验证器（保留用于 API Token 验证）
	tokenValidator := middleware.NewCompositeTokenValidator(repo)

	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// 全局中间件
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.RequestLoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(100, time.Minute))

	// 静态文件服务（Web UI）
	router.Static("/static", "./web/static")
	router.GET("/", func(c *gin.Context) {
		c.File("./web/static/index.html")
	})

	// 公开访问的文件服务（不需要 Token）
	fileHandler := handler.NewFileHandler(repo, config.AppCfg.Share.Dir)
	router.GET("/f/:uuid", fileHandler.ServeFile)
	router.GET("/f/:uuid/*filename", fileHandler.ServeFile) // 支持带文件名后缀的URL

	// API 路由组
	api := router.Group("/api/v1")
	{
		// 认证路由（不需要登录）
		authHandler := handler.NewAuthHandler(repo)
		api.POST("/auth/login", authHandler.Login)

		// 需要会话认证的路由（仅会话）
		sessionProtected := api.Group("")
		sessionProtected.Use(middleware.SessionAuthMiddleware(repo))
		{
			// 认证相关
			sessionProtected.POST("/auth/logout", authHandler.Logout)
			sessionProtected.GET("/auth/me", authHandler.GetCurrentUser)
			sessionProtected.PUT("/auth/password", authHandler.ChangePassword)

			// 文件夹管理
			folderHandler := handler.NewFolderHandler(repo, config.AppCfg.Share.Dir)
			sessionProtected.POST("/folders", folderHandler.CreateFolder)
			sessionProtected.GET("/folders", folderHandler.ListFolders)
			sessionProtected.GET("/folders/tree", folderHandler.GetFolderTree)
			sessionProtected.DELETE("/folders/:id", folderHandler.DeleteFolder)
			sessionProtected.GET("/folders/:id/files", folderHandler.GetFolderFiles)

			// 管理员功能
			adminHandler := handler.NewAdminHandler(repo, config.AppCfg.Share.Dir)
			sessionProtected.POST("/admin/scan", adminHandler.ScanFiles)
			sessionProtected.GET("/admin/stats", adminHandler.GetStats)
			sessionProtected.GET("/admin/recent", adminHandler.GetRecentFiles)

			// 用户管理
			userHandler := handler.NewUserHandler(repo)
			sessionProtected.GET("/users", userHandler.ListUsers)
			sessionProtected.GET("/users/:id", userHandler.GetUser)
			sessionProtected.POST("/users", userHandler.CreateUser)
			sessionProtected.PUT("/users/:id", userHandler.UpdateUser)
			sessionProtected.DELETE("/users/:id", userHandler.DeleteUser)
		}

		// 支持会话和 Token 认证的路由（向后兼容）
		combinedProtected := api.Group("")
		combinedProtected.Use(middleware.CombinedAuthMiddleware(repo, tokenValidator))
		{
			// 文件管理
			combinedProtected.GET("/files", fileHandler.ListFiles)
			combinedProtected.GET("/files/:uuid", fileHandler.GetFileInfo)
			combinedProtected.DELETE("/files/:uuid", fileHandler.DeleteFile)
			combinedProtected.GET("/files/dir", fileHandler.GetFilesByDir)

			// 文件上传
			uploadHandler := handler.NewUploadHandler(repo, config.AppCfg.Share.Dir)
			combinedProtected.POST("/upload", uploadHandler.UploadFile)
			combinedProtected.POST("/upload/batch", uploadHandler.UploadMultipleFiles)

			// 编码查询
			combinedProtected.GET("/query/:code", uploadHandler.QueryByCode)
		}
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 启动 HTTP 服务器
	srv := &http.Server{
		Addr:    config.GetAddress(),
		Handler: router,
	}

	go func() {
		middleware.Logger.Info("quickfs service started", zap.String("address", config.GetAddress()))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			middleware.Logger.Error("failed to start server", zap.Error(err))
			os.Exit(1)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	middleware.Logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		middleware.Logger.Error("server forced to shutdown", zap.Error(err))
	}

	repo.Close()
	middleware.Sync()

	middleware.Logger.Info("server exited gracefully")
}
