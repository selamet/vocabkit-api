package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/middleware"
	"github.com/selamet/vocabkit-api/internal/service"
)

type UserHandler struct {
	userSvc    *service.UserService
	profileSvc *service.ProfileService
}

func NewUserHandler(userSvc *service.UserService, profileSvc *service.ProfileService) *UserHandler {
	return &UserHandler{userSvc: userSvc, profileSvc: profileSvc}
}

func (h *UserHandler) GetMe(c *gin.Context) {
	user, err := h.userSvc.GetMe(c.Request.Context(), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	var req service.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userSvc.UpdateMe(c.Request.Context(), middleware.GetUserID(c), req)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	profile, err := h.profileSvc.GetProfile(c.Request.Context(), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, profile)
}
