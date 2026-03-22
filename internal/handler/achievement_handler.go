package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/middleware"
	"github.com/selamet/vocabkit-api/internal/service"
)

type AchievementHandler struct {
	achieveSvc *service.AchievementService
}

func NewAchievementHandler(achieveSvc *service.AchievementService) *AchievementHandler {
	return &AchievementHandler{achieveSvc: achieveSvc}
}

func (h *AchievementHandler) GetAll(c *gin.Context) {
	achievements, err := h.achieveSvc.GetAll(c.Request.Context(), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, achievements)
}
