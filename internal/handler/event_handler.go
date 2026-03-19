package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/usecase"
)

type EventHandler struct {
	uc *usecase.EventUsecase
}

func NewEventHandler(uc *usecase.EventUsecase) *EventHandler {
	return &EventHandler{uc: uc}
}

// ProcessBatch godoc
// @Summary Пакетная отправка событий
// @Description Принимает массив событий. Валидация: обязательные поля (id, event_type, decision_id, subject_id), тип события из каталога, required_fields и field_validations. Дедупликация по event_id. Конверсии требуют наличия экспозиции (decision_id).
// @Tags События
// @Accept json
// @Produce json
// @Param body body domain.EventBatchRequest true "Массив событий"
// @Success 200 {object} domain.EventBatchResult
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/batch [post]
func (h *EventHandler) ProcessBatch(c *gin.Context) {
	var req domain.EventBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Events == nil {
		req.Events = []domain.IncomingEvent{}
	}
	result, err := h.uc.ProcessEventBatch(c.Request.Context(), req)
	if err != nil {
		slog.Error("process event batch failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, result)
}
