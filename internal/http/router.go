package http

import (
	"github.com/AndreiShkolnyi/crud-api/internal/http/handlers"
	"github.com/AndreiShkolnyi/crud-api/internal/middleware"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	r *gin.Engine,
	taskService service.Service,
	userService *service.UserService,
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

}
