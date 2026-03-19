package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	_ "github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/usecase"
)

type ReportHandler struct {
	uc *usecase.ReportUsecase
}

func NewReportHandler(uc *usecase.ReportUsecase) *ReportHandler {
	return &ReportHandler{uc: uc}
}

// GetMetricCatalog godoc
// @Summary Каталог метрик
// @Description Возвращает список метрик с формулами вычисления для отчётов
// @Tags Отчёты
// @Produce json
// @Success 200 {array} domain.Metric
// @Failure 500 {object} map[string]string
// @Router /metrics/catalog [get]
func (h *ReportHandler) GetMetricCatalog(c *gin.Context) {
	list, err := h.uc.GetMetricCatalog(c.Request.Context())
	if err != nil {
		slog.Error("get metric catalog failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetReport godoc
// @Summary Отчёт по эксперименту
// @Description Агрегация по вариантам за период. from, to — RFC3339. Дефолт: started_at эксперимента до now
// @Tags Отчёты
// @Produce json
// @Param id path string true "ID эксперимента"
// @Param from query string false "Начало периода (RFC3339)"
// @Param to query string false "Конец периода (RFC3339)"
// @Success 200 {object} domain.ExperimentReport
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /experiments/{id}/report [get]
func (h *ReportHandler) GetReport(c *gin.Context) {
	id := c.Param("id")
	var from, to *time.Time
	if s := c.Query("from"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			from = &t
		}
	}
	if s := c.Query("to"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			to = &t
		}
	}

	report, err := h.uc.GetReport(c.Request.Context(), id, from, to)
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}
