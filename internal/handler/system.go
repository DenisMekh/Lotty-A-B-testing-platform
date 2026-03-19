package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/repository"
)

type SystemHandler struct {
	health repository.HealthChecker
}

func NewSystemHandler(health repository.HealthChecker) *SystemHandler {
	return &SystemHandler{health: health}
}

// Health godoc
// @Summary Проверка живости сервиса
// @Description Возвращает статус ок без проверки зависимостей
// @Tags Система
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *SystemHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Ready godoc
// @Summary Проверка готовности сервиса
// @Description Проверяет подключение к базе данных
// @Tags Система
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /ready [get]
func (h *SystemHandler) Ready(c *gin.Context) {
	if err := h.health.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "недоступно",
			"error":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
