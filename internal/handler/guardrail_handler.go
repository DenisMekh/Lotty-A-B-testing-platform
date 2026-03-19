package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type GuardrailHandler struct {
	uc *usecase.GuardrailUseCase
}

func NewGuardrailHandler(uc *usecase.GuardrailUseCase) *GuardrailHandler {
	return &GuardrailHandler{uc: uc}
}

// AddGuardrail godoc
// @Summary Добавить guardrail-правило
// @Description Добавляет правило безопасности. Только для эксперимента в статусе draft. metric_key: error_rate, latency_avg, latency_p95. action: pause, rollback. Требуется роль admin или experimenter.
// @Tags Безопасность
// @Accept json
// @Produce json
// @Param X-User-ID header string false "Идентификатор пользователя"
// @Param X-User-Role header string true "Роль: admin, experimenter"
// @Param id path string true "ID эксперимента"
// @Param body body dto.AddGuardrailRequest true "Правило"
// @Success 201 {object} domain.GuardrailRule
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/guardrails [post]
func (h *GuardrailHandler) AddGuardrail(c *gin.Context) {
	id := c.Param("id")
	var req dto.AddGuardrailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	gr := &domain.GuardrailRule{
		MetricKey:     req.MetricKey,
		Threshold:     req.Threshold,
		WindowMinutes: req.WindowMinutes,
		Action:        req.Action,
	}
	if err := h.uc.AddRule(c.Request.Context(), id, gr); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gr)
}

// ListGuardrails godoc
// @Summary Список guardrail-правил эксперимента
// @Description Возвращает все правила безопасности для эксперимента
// @Tags Безопасность
// @Produce json
// @Param id path string true "ID эксперимента"
// @Success 200 {array} domain.GuardrailRule
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /experiments/{id}/guardrails [get]
func (h *GuardrailHandler) ListGuardrails(c *gin.Context) {
	list, err := h.uc.ListRules(c.Request.Context(), c.Param("id"))
	if err != nil {
		slog.Error("list guardrails failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// DeleteGuardrail godoc
// @Summary Удаление guardrail-правила
// @Description Удаляет правило безопасности. Только для эксперимента в статусе draft.
// @Tags Безопасность
// @Param id path string true "ID эксперимента"
// @Param gid path string true "ID guardrail-правила"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/guardrails/{gid} [delete]
func (h *GuardrailHandler) DeleteGuardrail(c *gin.Context) {
	id := c.Param("id")
	gid := c.Param("gid")
	if err := h.uc.Delete(c.Request.Context(), id, gid); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UpdateGuardrail godoc
// @Summary Обновление guardrail-правила
// @Description Обновляет правило безопасности. Только для эксперимента в статусе draft.
// @Tags Безопасность
// @Accept json
// @Produce json
// @Param id path string true "ID эксперимента"
// @Param gid path string true "ID guardrail-правила"
// @Param body body dto.UpdateGuardrailRequest true "Обновлённые данные"
// @Success 200 {object} domain.GuardrailRule
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/guardrails/{gid} [put]
func (h *GuardrailHandler) UpdateGuardrail(c *gin.Context) {
	id := c.Param("id")
	gid := c.Param("gid")
	var req dto.UpdateGuardrailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	gr := &domain.GuardrailRule{
		ID:            gid,
		MetricKey:     req.MetricKey,
		Threshold:     req.Threshold,
		WindowMinutes: req.WindowMinutes,
		Action:        req.Action,
	}
	if err := h.uc.Update(c.Request.Context(), id, gr); err != nil {
		writeBusinessError(c, err)
		return
	}
	gr.ExperimentID = id
	c.JSON(http.StatusOK, gr)
}

// ListTriggers godoc
// @Summary История срабатываний guardrails
// @Description Возвращает все срабатывания guardrails для эксперимента с метрикой, порогом, фактическим значением, действием и временем
// @Tags Безопасность
// @Produce json
// @Param id path string true "ID эксперимента"
// @Success 200 {array} domain.GuardrailTrigger
// @Failure 500 {object} map[string]string
// @Router /experiments/{id}/guardrail-triggers [get]
func (h *GuardrailHandler) ListTriggers(c *gin.Context) {
	list, err := h.uc.ListTriggers(c.Request.Context(), c.Param("id"))
	if err != nil {
		slog.Error("list guardrail triggers failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, list)
}
