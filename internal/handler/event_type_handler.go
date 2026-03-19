package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type EventTypeHandler struct {
	uc *usecase.EventTypeUsecase
}

func NewEventTypeHandler(uc *usecase.EventTypeUsecase) *EventTypeHandler {
	return &EventTypeHandler{uc: uc}
}

// Create godoc
// @Summary Создание типа события
// @Description Регистрирует новый тип события. required_fields — список обязательных полей в properties. field_validations — валидация типов: {"field": {"type": "string"}}. Типы: string, number, boolean, object, array.
// @Tags Типы событий
// @Accept json
// @Produce json
// @Param body body dto.CreateEventTypeRequest true "Данные типа"
// @Success 201 {object} domain.EventType
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /event-types [post]
func (h *EventTypeHandler) Create(c *gin.Context) {
	var req dto.CreateEventTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	et := &domain.EventType{
		Name:             req.Name,
		DisplayName:      req.DisplayName,
		Description:      req.Description,
		RequiredFields:   req.RequiredFields,
		FieldValidations: req.FieldValidations,
		RequiresExposure: req.RequiresExposure,
		IsExposure:       req.IsExposure,
	}
	if err := h.uc.Create(c.Request.Context(), et); err != nil {
		slog.Error("create event type failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, et)
}

// List godoc
// @Summary Список типов событий
// @Description Возвращает все зарегистрированные типы событий
// @Tags Типы событий
// @Produce json
// @Success 200 {array} domain.EventType
// @Failure 500 {object} map[string]string
// @Router /event-types [get]
func (h *EventTypeHandler) List(c *gin.Context) {
	list, err := h.uc.List(c.Request.Context())
	if err != nil {
		slog.Error("list event types failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, list)
}
