package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type MetricHandler struct {
	uc *usecase.MetricUsecase
}

func NewMetricHandler(uc *usecase.MetricUsecase) *MetricHandler {
	return &MetricHandler{uc: uc}
}

// Create godoc
// @Summary Создание метрики
// @Description Добавляет новую метрику в каталог. aggregation_type: count, rate, avg, p95
// @Tags Метрики
// @Accept json
// @Produce json
// @Param body body dto.CreateMetricRequest true "Данные метрики"
// @Success 201 {object} domain.Metric
// @Failure 400 {object} map[string]string
// @Router /metrics [post]
func (h *MetricHandler) Create(c *gin.Context) {
	var req dto.CreateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	m := &domain.Metric{
		Name:            req.Name,
		DisplayName:     req.DisplayName,
		Description:     req.Description,
		AggregationType: req.AggregationType,
		EventType:       req.EventType,
		PropertyKey:     req.PropertyKey,
	}
	if err := h.uc.Create(c.Request.Context(), m); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, m)
}
