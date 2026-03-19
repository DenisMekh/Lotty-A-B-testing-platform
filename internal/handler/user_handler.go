package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type UserHandler struct {
	uc *usecase.UserUsecase
}

func NewUserHandler(uc *usecase.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

// Create godoc
// @Summary Создание пользователя
// @Description Создает нового пользователя. Требуется роль admin
// @Tags Пользователи
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param body body dto.CreateUserRequest true "Данные пользователя"
// @Success 201 {object} domain.User
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.uc.CreateUser(c.Request.Context(), c.GetString("user_role"), req.Username, req.Role)
	if err != nil {
		writeBusinessError(c, err)
		return
	}

	c.JSON(http.StatusCreated, user)
}

// List godoc
// @Summary Список пользователей
// @Description Возвращает всех пользователей системы
// @Tags Пользователи
// @Produce json
// @Success 200 {array} domain.User
// @Failure 500 {object} map[string]string
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	users, err := h.uc.ListUsers(c.Request.Context())
	if err != nil {
		slog.Error("list users failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetByID godoc
// @Summary Получение пользователя по ID
// @Description Возвращает пользователя по идентификатору
// @Tags Пользователи
// @Produce json
// @Param id path string true "Идентификатор пользователя"
// @Success 200 {object} domain.User
// @Failure 404 {object} map[string]string
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	user, err := h.uc.GetUser(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// UpdateRole godoc
// @Summary Изменение роли пользователя
// @Description Обновляет роль пользователя. Требуется роль admin
// @Tags Пользователи
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param id path string true "Идентификатор пользователя"
// @Param body body dto.UpdateRoleRequest true "Новая роль"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/{id}/role [patch]
func (h *UserHandler) UpdateRole(c *gin.Context) {
	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.uc.UpdateRole(c.Request.Context(), c.GetString("user_role"), c.Param("id"), req.Role); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}
