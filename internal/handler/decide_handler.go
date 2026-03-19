package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type DecideHandler struct {
	uc *usecase.DecideUseCase
}

func NewDecideHandler(uc *usecase.DecideUseCase) *DecideHandler {
	return &DecideHandler{uc: uc}
}

// Decide godoc
// @Summary Принятие решения
// @Description Возвращает значения фича-флагов для субъекта с учётом активных экспериментов, таргетинга и лимитов участия
// @Tags Решения
// @Accept json
// @Produce json
// @Param body body dto.DecideRequest true "subject_id, attributes, flag_keys"
// @Success 200 {object} dto.DecideResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /decide [post]
func (h *DecideHandler) Decide(c *gin.Context) {
	var req dto.DecideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Attributes == nil {
		req.Attributes = make(map[string]interface{})
	}
	result, err := h.uc.Decide(c.Request.Context(), req.SubjectID, req.Attributes, req.FlagKeys)
	if err != nil {
		slog.Error("decide failed", "error", err, "request_id", c.GetString("request_id"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка"})
		return
	}
	c.JSON(http.StatusOK, dto.DecideResponse{
		Decisions:         result.Decisions,
		ConflictsResolved: result.ConflictsResolved,
	})
}
