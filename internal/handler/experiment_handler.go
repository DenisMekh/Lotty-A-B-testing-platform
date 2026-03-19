package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type ExperimentHandler struct {
	uc        *usecase.ExperimentUsecase
	lifecycle *usecase.ExperimentLifecycleUseCase
}

func NewExperimentHandler(uc *usecase.ExperimentUsecase, lifecycle *usecase.ExperimentLifecycleUseCase) *ExperimentHandler {
	return &ExperimentHandler{uc: uc, lifecycle: lifecycle}
}

// Create godoc
// @Summary Создание эксперимента
// @Description Создает новый эксперимент. Требуется роль experimenter или admin
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param body body dto.CreateExperimentRequest true "Данные эксперимента"
// @Success 201 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments [post]
func (h *ExperimentHandler) Create(c *gin.Context) {
	var req dto.CreateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	exp := &domain.Experiment{
		Name:               req.Name,
		FlagKey:            req.FlagKey,
		Status:             req.Status,
		OwnerID:            req.OwnerID,
		AudiencePercentage: req.AudiencePercentage,
		TargetingRules:     req.TargetingRules,
		ConfigVersion:      1,
		Description:        req.Description,
		Hypothesis:         req.Hypothesis,
		Variants:           req.Variants,
		MetricIDs:          req.MetricIDs,
		ConflictDomains:    req.ConflictDomains,
		ConflictPolicy:     req.ConflictPolicy,
		Priority:           req.Priority,
		Bid:                req.Bid,
	}
	if exp.ConflictPolicy == "" {
		exp.ConflictPolicy = domain.PolicyMutualExclusion
	}
	if exp.Status == "" {
		exp.Status = domain.StatusDraft
	}
	if err := h.uc.Create(c.Request.Context(), c.GetString("user_role"), exp); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, exp)
}

// List godoc
// @Summary Список экспериментов
// @Description Возвращает все эксперименты
// @Tags Эксперименты
// @Produce json
// @Success 200 {array} domain.Experiment
// @Failure 500 {object} map[string]string
// @Router /experiments [get]
func (h *ExperimentHandler) List(c *gin.Context) {
	experiments, err := h.uc.List(c.Request.Context())
	if err != nil {
		slog.Error("list experiments failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, experiments)
}

// GetByID godoc
// @Summary Получение эксперимента по ID
// @Description Возвращает эксперимент с вариантами
// @Tags Эксперименты
// @Produce json
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 404 {object} map[string]string
// @Router /experiments/{id} [get]
func (h *ExperimentHandler) GetByID(c *gin.Context) {
	exp, err := h.uc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, exp)
}

// Update godoc
// @Summary Обновление эксперимента
// @Description Обновляет эксперимент. Только для статуса draft
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param id path string true "Идентификатор эксперимента"
// @Param body body dto.UpdateExperimentRequest true "Обновляемые поля"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id} [put]
func (h *ExperimentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	var req dto.UpdateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.AudiencePercentage > 0 {
		existing.AudiencePercentage = req.AudiencePercentage
	}
	if req.TargetingRules != nil {
		existing.TargetingRules = req.TargetingRules
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Hypothesis != "" {
		existing.Hypothesis = req.Hypothesis
	}
	if len(req.Variants) > 0 {
		existing.Variants = req.Variants
	}
	if len(req.MetricIDs) > 0 {
		existing.MetricIDs = req.MetricIDs
	}
	if req.ConflictDomains != nil {
		existing.ConflictDomains = req.ConflictDomains
	}
	if req.ConflictPolicy != "" {
		existing.ConflictPolicy = req.ConflictPolicy
	}
	existing.Priority = req.Priority
	existing.Bid = req.Bid
	if err := h.uc.Update(c.Request.Context(), c.GetString("user_role"), c.GetString("user_id"), existing); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusOK, existing)
}

// SubmitForReview godoc
// @Summary Отправить эксперимент на ревью
// @Description Переводит эксперимент из черновика в статус «на ревью». Проверяются варианты, веса и наличие контрольной группы
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/submit-review [post]
func (h *ExperimentHandler) SubmitForReview(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.SubmitForReview(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Review godoc
// @Summary Ревью эксперимента
// @Description Одобрить, отклонить или запросить доработки. Доступно аппруверам из группы владельца или админам
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор ревьюера"
// @Param id path string true "Идентификатор эксперимента"
// @Param body body dto.ReviewRequest true "Решение по ревью"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/review [post]
func (h *ExperimentHandler) Review(c *gin.Context) {
	id := c.Param("id")
	reviewerID := c.GetString("user_id")
	if reviewerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	var req dto.ReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.lifecycle.Review(c.Request.Context(), id, reviewerID, req.Decision, req.Comment); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Start godoc
// @Summary Запустить эксперимент
// @Description Переводит одобренный эксперимент в статус «запущен». Блокируется при наличии другого активного эксперимента на том же флаге
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/start [post]
func (h *ExperimentHandler) Start(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.Start(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Pause godoc
// @Summary Поставить эксперимент на паузу
// @Description Временно останавливает раздачу вариантов
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/pause [post]
func (h *ExperimentHandler) Pause(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.Pause(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Resume godoc
// @Summary Возобновить эксперимент
// @Description Возвращает эксперимент из паузы в статус «запущен»
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/resume [post]
func (h *ExperimentHandler) Resume(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.Resume(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Complete godoc
// @Summary Завершить эксперимент
// @Description Фиксирует исход: rollout победителя, rollback или отсутствие эффекта. Обязателен комментарий
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Param body body dto.CompleteRequest true "Итог и обоснование"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/complete [post]
func (h *ExperimentHandler) Complete(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	var req dto.CompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.lifecycle.Complete(c.Request.Context(), id, actorID, req.ConclusionType, req.Comment, req.WinnerVariantID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Archive godoc
// @Summary Архивировать эксперимент
// @Description Переводит завершённый эксперимент в архив
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/archive [post]
func (h *ExperimentHandler) Archive(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.Archive(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}

// Reopen godoc
// @Summary Вернуть отклоненный эксперимент в черновик
// @Description Переводит отклоненный эксперимент обратно в статус draft для доработки
// @Tags Эксперименты
// @Accept json
// @Produce json
// @Param X-User-ID header string true "Идентификатор пользователя"
// @Param id path string true "Идентификатор эксперимента"
// @Success 200 {object} domain.Experiment
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /experiments/{id}/reopen [post]
func (h *ExperimentHandler) Reopen(c *gin.Context) {
	id := c.Param("id")
	actorID := c.GetString("user_id")
	if actorID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуется заголовок X-User-ID"})
		return
	}
	if err := h.lifecycle.Reopen(c.Request.Context(), id, actorID); err != nil {
		writeBusinessError(c, err)
		return
	}
	exp, _ := h.uc.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, exp)
}
