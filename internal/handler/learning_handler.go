package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type LearningHandler struct {
	uc *usecase.LearningUsecase
}

func NewLearningHandler(uc *usecase.LearningUsecase) *LearningHandler {
	return &LearningHandler{uc: uc}
}

// Create godoc
// @Summary Создание вывода
// @Description Сохраняет выводы завершённого эксперимента в базу знаний. Эксперимент должен быть completed/archived
// @Tags Выводы
// @Accept json
// @Produce json
// @Param X-User-ID header string true "ID пользователя"
// @Param X-User-Role header string true "Роль (admin, experimenter)"
// @Param body body dto.CreateLearningRequest true "Данные вывода"
// @Success 201 {object} map[string]interface{} "{\"data\": {...}}"
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings [post]
func (h *LearningHandler) Create(c *gin.Context) {
	callerID := c.GetString("user_id")
	callerRole := c.GetString("user_role")
	if callerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}

	var req dto.CreateLearningRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	l := &domain.Learning{
		ExperimentID:     req.ExperimentID,
		Hypothesis:       req.Hypothesis,
		PrimaryMetric:    req.PrimaryMetric,
		GuardrailsUsed:   req.GuardrailsUsed,
		Result:           req.Result,
		ResultComment:    req.ResultComment,
		WinnerVariant:    req.WinnerVariant,
		TargetingSummary: req.TargetingSummary,
		Tags:             req.Tags,
		Notes:            req.Notes,
		ReportLink:       req.ReportLink,
		TicketLink:       req.TicketLink,
	}
	if l.GuardrailsUsed == nil {
		l.GuardrailsUsed = []string{}
	}
	if l.Tags == nil {
		l.Tags = []string{}
	}

	if err := h.uc.Create(c.Request.Context(), callerID, callerRole, l); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": l})
}

// GetByID godoc
// @Summary Получение вывода по ID
// @Description Возвращает вывод по идентификатору
// @Tags Выводы
// @Produce json
// @Param id path string true "ID вывода"
// @Success 200 {object} map[string]interface{} "{\"data\": {...}}"
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings/{id} [get]
func (h *LearningHandler) GetByID(c *gin.Context) {
	l, err := h.uc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": l})
}

// Update godoc
// @Summary Обновление вывода
// @Description Обновляет вывод. Только создатель или admin
// @Tags Выводы
// @Accept json
// @Produce json
// @Param X-User-ID header string true "ID пользователя"
// @Param X-User-Role header string true "Роль"
// @Param id path string true "ID вывода"
// @Param body body dto.UpdateLearningRequest true "Обновляемые поля"
// @Success 200 {object} map[string]interface{} "{\"data\": {...}}"
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings/{id} [put]
func (h *LearningHandler) Update(c *gin.Context) {
	id := c.Param("id")
	callerID := c.GetString("user_id")
	callerRole := c.GetString("user_role")
	if callerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}

	existing, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		writeBusinessError(c, err)
		return
	}

	var req dto.UpdateLearningRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	l := &domain.Learning{
		ID:               existing.ID,
		ExperimentID:     existing.ExperimentID,
		ExperimentName:   existing.ExperimentName,
		FlagKey:          existing.FlagKey,
		Hypothesis:       req.Hypothesis,
		PrimaryMetric:    req.PrimaryMetric,
		GuardrailsUsed:   req.GuardrailsUsed,
		Result:           req.Result,
		ResultComment:    req.ResultComment,
		WinnerVariant:    req.WinnerVariant,
		TargetingSummary: req.TargetingSummary,
		Tags:             req.Tags,
		Notes:            req.Notes,
		ReportLink:       req.ReportLink,
		TicketLink:       req.TicketLink,
		CreatedBy:        existing.CreatedBy,
		CreatedAt:        existing.CreatedAt,
	}
	if l.GuardrailsUsed == nil {
		l.GuardrailsUsed = []string{}
	}
	if l.Tags == nil {
		l.Tags = []string{}
	}

	if err := h.uc.Update(c.Request.Context(), callerID, callerRole, l); err != nil {
		writeBusinessError(c, err)
		return
	}
	// Обновить updated_at из репозитория
	updated, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, gin.H{"data": updated})
}

// GetByExperimentID godoc
// @Summary Получение вывода по эксперименту
// @Description Возвращает вывод для указанного эксперимента
// @Tags Выводы
// @Produce json
// @Param experiment_id path string true "ID эксперимента"
// @Success 200 {object} map[string]interface{} "{\"data\": {...}}"
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings/by-experiment/{experiment_id} [get]
func (h *LearningHandler) GetByExperimentID(c *gin.Context) {
	l, err := h.uc.GetByExperimentID(c.Request.Context(), c.Param("experiment_id"))
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": l})
}

// Search godoc
// @Summary Поиск выводов
// @Description Полнотекстовый поиск и фильтры: q, flag_key, result, tag, metric, date_from, date_to
// @Tags Выводы
// @Produce json
// @Param q query string false "Поисковый запрос (FTS)"
// @Param flag_key query string false "Фильтр по флагу"
// @Param result query string false "Фильтр по результату (rollout, rollback, no_effect)"
// @Param tag query string false "Фильтр по тегу"
// @Param metric query string false "Фильтр по primary_metric"
// @Param date_from query string false "Начало периода (RFC3339)"
// @Param date_to query string false "Конец периода (RFC3339)"
// @Success 200 {object} map[string]interface{} "{\"data\": [...]}"
// @Failure 500 {object} map[string]string
// @Router /learnings/search [get]
func (h *LearningHandler) Search(c *gin.Context) {
	filter := domain.LearningFilter{
		Query:         c.Query("q"),
		FlagKey:       c.Query("flag_key"),
		OwnerID:       c.Query("owner_id"),
		Result:        c.Query("result"),
		Tag:           c.Query("tag"),
		PrimaryMetric: c.Query("metric"),
	}
	if s := c.Query("date_from"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			filter.DateFrom = &t
		}
	}
	if s := c.Query("date_to"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			filter.DateTo = &t
		}
	}

	list, err := h.uc.Search(c.Request.Context(), filter)
	if err != nil {
		slog.Error("search learnings failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// DeleteLearning godoc
// @Summary Удаление записи из библиотеки знаний
// @Description Удаляет learning по ID
// @Tags Выводы
// @Param id path string true "ID записи"
// @Success 204
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings/{id} [delete]
func (h *LearningHandler) DeleteLearning(c *gin.Context) {
	id := c.Param("id")
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// FindSimilar godoc
// @Summary Похожие выводы
// @Description Находит похожие завершённые эксперименты по флагу, тегам, метрике и результату
// @Tags Выводы
// @Produce json
// @Param experiment_id path string true "ID эксперимента"
// @Param limit query int false "Макс. количество (по умолчанию 5)"
// @Success 200 {object} map[string]interface{} "{\"data\": [...]}"
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /learnings/similar/{experiment_id} [get]
func (h *LearningHandler) FindSimilar(c *gin.Context) {
	experimentID := c.Param("experiment_id")
	limit := 5
	if s := c.Query("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}

	matches, err := h.uc.FindSimilar(c.Request.Context(), experimentID, limit)
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": matches})
}
