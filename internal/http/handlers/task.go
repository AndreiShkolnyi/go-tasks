package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service service.Service
}

func NewTaskHandler(service service.Service) *TaskHandler {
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

	task, err := h.service.CreateTask(c.Request.Context(), input.Title, input.Description)
	if err != nil {
		if errors.Is(err, errors.New("task already exists")) {
			c.JSON(http.StatusConflict, gin.H{"error": "task already exists"})
			return
		}
		fmt.Printf("from error %s", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	c.JSON(http.StatusCreated, task)
}
