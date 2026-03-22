package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/domain"
	"github.com/selamet/vocabkit-api/internal/service"
)

func respondErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
