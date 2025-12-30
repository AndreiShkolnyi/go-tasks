package main

import (
	"context"
	"fmt"
	"log"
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
	"github.com/AndreiShkolnyi/crud-api/internal/middleware"
	"github.com/AndreiShkolnyi/crud-api/internal/repository"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
		logger.Log.Error("config error: %v", zap.Error(err))
	}

	pool, err := db.NewPostgresPool(ctx, db.PostgresConfig{
		DSN: cfg.Postgres.DSN,
	})
	if err != nil {
		logger.Log.Error("postgres init error: %v", zap.Error(err))
	}
	defer pool.Close()

	metrics.Register()

	redisCache := cache.NewRedis(cfg.Redis.Addr, cfg.Redis.Password, logger.Log)
	taskRepo := repository.NewTaskRepository(pool)
	taskService := service.NewTaskService(taskRepo, redisCache)

	userRepo := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepo, redisCache)

	router := gin.New()
	router.Use(
		middleware.RequestID(),
		middleware.ZapLogger(logger.Log),
		middleware.ZapRecovery(logger.Log),
		middleware.SecurityHeaders(),
		middleware.CORSMiddleware(),
		middleware.CompressionMiddleware(),
		middleware.Timeout(3*time.Second),
		middleware.MaxBodySize(1<<20),
		metrics.Middleware(),
	)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	myHttp.RegisterRoutes(router, taskService, userService, cfg.App.JWTSecret)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.App.Port),
		Handler: router,
	}

	go func() {
		log.Printf("http server listening on port %d", cfg.App.Port)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
