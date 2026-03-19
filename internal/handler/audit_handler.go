package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/repository"
)

type AuditHandler struct {
	auditRepo  repository.AuditLogRepository
	reviewRepo repository.ReviewRepository
}

func NewAuditHandler(auditRepo repository.AuditLogRepository, reviewRepo repository.ReviewRepository) *AuditHandler {
	return &AuditHandler{auditRepo: auditRepo, reviewRepo: reviewRepo}
}

// ListAuditLog godoc
// @Summary Аудит-лог эксперимента
// @Description Возвращает историю действий с экспериментом: переходы статусов, ревью, guardrail-события
// @Tags Эксперименты
// @Produce json
// @Param id path string true "ID эксперимента"
// @Success 200 {array} domain.AuditEntry
// @Failure 500 {object} map[string]string
// @Router /experiments/{id}/audit [get]
func (h *AuditHandler) ListAuditLog(c *gin.Context) {
	id := c.Param("id")
	list, err := h.auditRepo.ListByEntity(c.Request.Context(), "experiment", id)
	if err != nil {
		slog.Error("list audit log failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}

	// Также добавляем записи guardrail_trigger для полноты картины
	triggers, err := h.auditRepo.ListByEntity(c.Request.Context(), "guardrail_trigger", id)
	if err == nil && len(triggers) > 0 {
		list = append(list, triggers...)
	}

	c.JSON(http.StatusOK, list)
}

// ListReviews godoc
// @Summary История ревью эксперимента
// @Description Возвращает все решения ревьюеров по эксперименту с комментариями
// @Tags Эксперименты
// @Produce json
// @Param id path string true "ID эксперимента"
// @Success 200 {array} domain.Review
// @Failure 500 {object} map[string]string
// @Router /experiments/{id}/reviews [get]
func (h *AuditHandler) ListReviews(c *gin.Context) {
	list, err := h.reviewRepo.ListByExperiment(c.Request.Context(), c.Param("id"))
	if err != nil {
		slog.Error("list reviews failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, list)
}
