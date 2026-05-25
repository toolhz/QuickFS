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
	"quickfs/internal/database"
	"quickfs/internal/handler"
	"quickfs/internal/middleware"
	"quickfs/internal/service"
)

func main() {
	configPath := flag.String("config", "configs/config.toml", "path to config file")
	shareDir := flag.String("share-dir", "", "override share directory")
	flag.Parse()

	if err := config.Load(*configPath, *shareDir); err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	if err := middleware.InitLogger(&config.AppCfg.Log); err != nil {
		fmt.Printf("failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer middleware.Sync()

	middleware.Logger.Info("starting quickfs service",
		zap.String("address", config.GetAddress()),
	)

	if err := database.InitDB(&config.AppCfg.Database); err != nil {
		middleware.Logger.Error("failed to init database", zap.Error(err))
		os.Exit(1)
	}
	defer database.Close()

	if err := service.StartFileScanner(&config.AppCfg.Share); err != nil {
		middleware.Logger.Error("failed to run file scanner", zap.Error(err))
		os.Exit(1)
	}

	if err := service.StartFileWatcher(config.AppCfg.Share.Dir); err != nil {
		middleware.Logger.Error("failed to start file watcher", zap.Error(err))
		os.Exit(1)
	}
	defer service.StopFileWatcher()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.RequestLoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RateLimitMiddleware(100, time.Minute))

	fileHandler := handler.NewFileHandler(config.AppCfg.Share.Dir)

	api := router.Group("/api/v1")
	{
		api.GET("/files", middleware.ValidateDirParam(), fileHandler.GetFilesByDir)
		api.GET("/files/:uuid", middleware.ValidateUUIDMiddleware("uuid"), fileHandler.GetFileByUUID)
	}

	{
	}

	srv := &http.Server{
		Addr:    config.GetAddress(),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			middleware.Logger.Error("failed to start server", zap.Error(err))
			os.Exit(1)
		}
	}()

	middleware.Logger.Info("quickfs service started successfully",
		zap.String("address", config.GetAddress()),
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	middleware.Logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		middleware.Logger.Error("server forced to shutdown", zap.Error(err))
	}

	service.StopFileWatcher()
	database.Close()
	middleware.Sync()

	middleware.Logger.Info("server exited gracefully")
}
