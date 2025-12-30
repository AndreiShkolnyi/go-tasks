package http

import (
	"time"

	"github.com/AndreiShkolnyi/crud-api/internal/config"
	"github.com/AndreiShkolnyi/crud-api/internal/http/handlers"
	"github.com/AndreiShkolnyi/crud-api/internal/metrics"
	"github.com/AndreiShkolnyi/crud-api/internal/middleware"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func SetupRouter(
	cfg *config.Config,
	logger *zap.Logger,
	taskService service.TaskServiceInterface,
	userService service.UserServiceInterface,
	secret string,
) *gin.Engine {

	router := gin.New()

	commonMiddleware := []gin.HandlerFunc{
		middleware.RequestID(),
		middleware.ZapLogger(logger),
		middleware.ZapRecovery(logger),
		middleware.SecurityHeaders(),
		middleware.CORSMiddleware(),
		middleware.CompressionMiddleware(),
		middleware.Timeout(3 * time.Second),
		middleware.MaxBodySize(1 << 20),
		metrics.Middleware(),
	}

	switch cfg.App.Env {
	case "local":
		commonMiddleware = append(commonMiddleware, gin.Logger())
	case "production":
		commonMiddleware = append(commonMiddleware, middleware.RateLimit(5, 5))
	}

	router.Use(commonMiddleware...)

	registerRoutes(cfg, router, taskService, userService, secret)

	return router
}

func registerRoutes(
	cfg *config.Config,
	r *gin.Engine,
	taskService service.TaskServiceInterface,
	userService service.UserServiceInterface,
	secret string,
) {
	taskHandler := handlers.NewTaskHandler(taskService)
	userHandler := handlers.NewUserHandler(userService, secret)

	protected := r.Group("/api")
	protected.Use(middleware.JWTMiddleware(secret))
	{
		protected.GET("/tasks/:id", taskHandler.GetByID)
		protected.GET("/tasks", taskHandler.GetAllTasks)
		protected.POST("/tasks", taskHandler.CreateTask)
		protected.PUT("/tasks/:id", taskHandler.UpdateTask)
		protected.DELETE("/tasks/:id", taskHandler.DeleteTask)

		protected.GET("/users/:id", userHandler.GetByID)
		protected.GET("/users", userHandler.GetAllUsers)
	}

	public := r.Group("/api")
	{
		public.POST("/signup", userHandler.Signup)
		public.POST("/login", userHandler.Login)
	}

	if cfg.App.Env == "local" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
}
