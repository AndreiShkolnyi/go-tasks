package handlers

import (
	"net/http"

	"github.com/AndreiShkolnyi/crud-api/internal/http/handlers/dto"
	"github.com/AndreiShkolnyi/crud-api/internal/service"
	"github.com/AndreiShkolnyi/crud-api/internal/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service service.UserServiceInterface
	secret  string
}

func NewUserHandler(service service.UserServiceInterface, secret string) *UserHandler {
	return &UserHandler{service: service, secret: secret}
}

// @Summary Create user
// @Description Create new user
// @Tags tasks
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /signup [post]
func (h *UserHandler) Signup(context *gin.Context) {
	var req dto.SignupRequest

	err := context.ShouldBindJSON(&req)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.Create(context.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user created successfully", "user": user})
}

// @Summary Login
// @Description Login
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /login [post]
func (h *UserHandler) Login(context *gin.Context) {
	var req dto.LoginRequest

	err := context.ShouldBindJSON(&req)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := h.service.ValidateCredentials(context.Request.Context(), req.Email, req.Password)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	token, err := utils.GenerateToken(req.Email, userId, h.secret)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.Header("Authorization", "Bearer "+token)
	context.JSON(http.StatusOK, gin.H{"message": "Login successful"})

}

// @Summary Get all users
// @Description Get all users
// @Tags user
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} model.User
// @Failure 404 {object} map[string]string
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"message": "User found"})
}

// @Summary Get all users
// @Description Get all users
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {array} model.User
// @Failure 404 {object} map[string]string
// @Router /users [get]
func (h *UserHandler) GetAllUsers(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"message": "User found"})
}
