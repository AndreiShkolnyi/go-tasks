package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AndreiShkolnyi/crud-api/internal/model"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service service.TaskServiceInterface
}

func NewTaskHandler(service service.TaskServiceInterface) *TaskHandler {
	return &TaskHandler{service: service}
}

// @Summary Get task by ID
// @Description Get a single task by ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} model.Task
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
		return
	}

	task, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// @Summary Get all tasks
// @Description Get all tasks
// @Tags tasks
// @Accept json
// @Produce json
// @Success 200 {array} model.Task
// @Failure 404 {object} map[string]string
// @Router /tasks [get]
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// @Summary Create a new task
// @Description Create a new task
// @Tags tasks
// @Accept json
// @Produce json
// @Success 200 {object} model.Task
// @Failure 404 {object} map[string]string
// @Router /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {

	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Print("from bind")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.GetInt64("userId")
	task, err := h.service.Create(c.Request.Context(), input.Title, input.Description, userId)
	if err != nil {
		if errors.Is(err, errors.New("task already exists")) {
			c.JSON(http.StatusConflict, gin.H{"error": "task already exists"})
			return
		}
		fmt.Printf("from error %s", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error", "text": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// @Summary Update task by ID
// @Description Update a single task by ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	taskId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
		return
	}

	task, err := h.service.GetByID(c, taskId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	if task.UserID != c.GetInt64("userId") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	}

	var updatedTask model.Task
	err = c.ShouldBindJSON(&updatedTask)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task"})
		return
	}

	updatedTask.ID = int(taskId)

	err = h.service.Update(c.Request.Context(), &updatedTask)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	c.JSON(http.StatusOK, updatedTask)
}

// @Summary Delete task by ID
// @Description Delete a single task by ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	taskId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
		return
	}

	_, err = h.service.GetByID(c, taskId)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	err = h.service.Delete(c.Request.Context(), taskId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}
