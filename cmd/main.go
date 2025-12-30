package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/AndreiShkolnyi/crud-api/docs"
	"github.com/AndreiShkolnyi/crud-api/internal/cache"
	"github.com/AndreiShkolnyi/crud-api/internal/config"
	"github.com/AndreiShkolnyi/crud-api/internal/db"
	myHttp "github.com/AndreiShkolnyi/crud-api/internal/http"
	"github.com/AndreiShkolnyi/crud-api/internal/logger"
	"github.com/AndreiShkolnyi/crud-api/internal/metrics"
	"github.com/AndreiShkolnyi/crud-api/internal/repository"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"go.uber.org/zap"
)

// @title Crud API
// @version 1.0
// @description This is a crud server.
// @host localhost:8080
// @BasePath /
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.InitLogger()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Log.Error("config load failed", zap.Error(err))
	}

	pool, err := db.NewPostgresPool(ctx, db.PostgresConfig{
		DSN: cfg.Postgres.DSN,
	})
	if err != nil {
		logger.Log.Error("postgres init error: ", zap.Error(err))
	}
	defer pool.Close()

	metrics.Register()

	redisCache := cache.NewRedis(cfg.Redis.Addr, cfg.Redis.Password, logger.Log)
	taskRepo := repository.NewTaskRepository(pool)
	taskService := service.NewTaskService(taskRepo, redisCache)

	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo, redisCache)

	r := myHttp.SetupRouter(cfg, logger.Log, taskService, userService, cfg.App.JWTSecret)

	srv := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.App.Port),
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		logger.Log.Info("server starting", zap.Int("port", cfg.App.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("server failed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Log.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Fatal("server forced shutdown", zap.Error(err))
	}
	logger.Log.Info("server exited gracefully")
}
