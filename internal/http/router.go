package http

import (
	"github.com/AndreiShkolnyi/crud-api/internal/http/handlers"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	r *gin.Engine,
	taskService service.Service,
) {
	taskHandler := handlers.NewTaskHandler(taskService)

	api := r.Group("/api")
	{
		api.GET("/tasks/:id", taskHandler.GetByID)
		api.GET("/tasks", taskHandler.GetAllTasks)
		api.POST("/tasks", taskHandler.CreateTask)
	}
}
