package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler/dto"
	"github.com/lotty-org/lotty/internal/usecase"
)

type ApproverGroupHandler struct {
	uc *usecase.ApproverGroupUsecase
}

func NewApproverGroupHandler(uc *usecase.ApproverGroupUsecase) *ApproverGroupHandler {
	return &ApproverGroupHandler{uc: uc}
}

// Create godoc
// @Summary Создать группу аппруверов
// @Description Настраивает список аппруверов и порог одобрений для experimenter. Только admin
// @Tags Аппруверы
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param body body dto.CreateApproverGroupRequest true "Данные группы"
// @Success 201 {object} domain.ApproverGroup
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /approver-groups [post]
func (h *ApproverGroupHandler) Create(c *gin.Context) {
	var req dto.CreateApproverGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	g := &domain.ApproverGroup{
		ExperimenterID: req.ExperimenterID,
		MinApprovals:   req.MinApprovals,
		ApproverIDs:    req.ApproverIDs,
	}
	if err := h.uc.Create(c.Request.Context(), c.GetString("user_role"), g); err != nil {
		writeBusinessError(c, err)
		return
	}
	c.JSON(http.StatusCreated, g)
}

// GetByExperimenterID godoc
// @Summary Получить группу аппруверов
// @Description Возвращает группу по experimenter_id. Доступно владельцу или admin
// @Tags Аппруверы
// @Produce json
// @Param experimenter_id path string true "Идентификатор experimenter"
// @Success 200 {object} domain.ApproverGroup
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /approver-groups/{experimenter_id} [get]
func (h *ApproverGroupHandler) GetByExperimenterID(c *gin.Context) {
	experimenterID := c.Param("experimenter_id")
	callerID := c.GetString("user_id")
	g, err := h.uc.GetByExperimenterID(c.Request.Context(), experimenterID, callerID)
	if err != nil {
		writeBusinessError(c, err)
		return
	}
	if g == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "группа не найдена"})
		return
	}
	c.JSON(http.StatusOK, g)
}

// Update godoc
// @Summary Обновить группу аппруверов
// @Description Изменяет порог и список аппруверов. Только admin
// @Tags Аппруверы
// @Accept json
// @Produce json
// @Param X-User-Role header string true "Роль вызывающего"
// @Param experimenter_id path string true "Идентификатор experimenter"
// @Param body body dto.UpdateApproverGroupRequest true "Обновляемые поля"
// @Success 200 {object} domain.ApproverGroup
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /approver-groups/{experimenter_id} [put]
func (h *ApproverGroupHandler) Update(c *gin.Context) {
	experimenterID := c.Param("experimenter_id")
	var req dto.UpdateApproverGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.Update(c.Request.Context(), c.GetString("user_role"), experimenterID, req.MinApprovals, req.ApproverIDs); err != nil {
		writeBusinessError(c, err)
		return
	}
	g, _ := h.uc.GetByExperimenterID(c.Request.Context(), experimenterID, c.GetString("user_id"))
	c.JSON(http.StatusOK, g)
}
