package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type FlagHandler struct {
	uc *usecase.FlagUsecase
}

func NewFlagHandler(uc *usecase.FlagUsecase) *FlagHandler {
	return &FlagHandler{uc: uc}
}

// Create godoc
// @Summary Создание feature flag
// @Description Создаёт новый фича-флаг. Поддерживаемые value_type: string, number, integer, float, boolean.
// @Tags Фича-флаги
// @Accept json
// @Produce json
// @Param body body dto.CreateFlagRequest true "Данные флага"
// @Success 201 {object} domain.FeatureFlag
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /flags [post]
func (h *FlagHandler) Create(c *gin.Context) {
	var req dto.CreateFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	flag := &domain.FeatureFlag{
		Key:          req.Key,
		ValueType:    req.ValueType,
		DefaultValue: req.DefaultValue,
		Description:  req.Description,
	}

	if err := h.uc.CreateFlag(c.Request.Context(), flag); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, flag)
}

// List godoc
// @Summary Список feature flags
// @Description Возвращает все feature flags
// @Tags Фича-флаги
// @Produce json
// @Success 200 {array} domain.FeatureFlag
// @Failure 500 {object} map[string]string
// @Router /flags [get]
func (h *FlagHandler) List(c *gin.Context) {
	flags, err := h.uc.ListFlags(c.Request.Context())
	if err != nil {
		slog.Error("list flags failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, flags)
}

// GetByKey godoc
// @Summary Получение feature flag по ключу
// @Description Возвращает feature flag по ключу
// @Tags Фича-флаги
// @Produce json
// @Param key path string true "Ключ флага"
// @Success 200 {object} domain.FeatureFlag
// @Failure 404 {object} map[string]string
// @Router /flags/{key} [get]
func (h *FlagHandler) GetByKey(c *gin.Context) {
	flag, err := h.uc.GetFlag(c.Request.Context(), c.Param("key"))
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, flag)
}

// DeleteFlag godoc
// @Summary Удаление фича-флага
// @Description Удаляет фича-флаг по ключу. Нельзя удалить флаг с активными экспериментами.
// @Tags Фича-флаги
// @Param key path string true "Ключ флага"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /flags/{key} [delete]
func (h *FlagHandler) DeleteFlag(c *gin.Context) {
	key := c.Param("key")
	if err := h.uc.Delete(c.Request.Context(), key); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UpdateFlag godoc
// @Summary Полное обновление фича-флага
// @Description Обновляет описание, тип значения и значение по умолчанию
// @Tags Фича-флаги
// @Accept json
// @Produce json
// @Param key path string true "Ключ флага"
// @Param body body dto.UpdateFlagRequest true "Обновлённые поля"
// @Success 200 {object} domain.FeatureFlag
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /flags/{key} [put]
func (h *FlagHandler) UpdateFlag(c *gin.Context) {
	key := c.Param("key")
	var req dto.UpdateFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	flag, err := h.uc.Update(c.Request.Context(), key, req.Description, req.ValueType, req.DefaultValue)
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, flag)
}

// UpdateDefault godoc
// @Summary Обновление значения по умолчанию
// @Description Обновляет default_value для feature flag. Тип должен соответствовать value_type
// @Tags Фича-флаги
// @Accept json
// @Produce json
// @Param key path string true "Ключ флага"
// @Param body body dto.UpdateDefaultRequest true "Новое значение"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /flags/{key}/default [patch]
func (h *FlagHandler) UpdateDefault(c *gin.Context) {
	var req dto.UpdateDefaultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.uc.UpdateDefault(c.Request.Context(), c.Param("key"), req.DefaultValue); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}
