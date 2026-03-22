package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const version = "0.1.0"

func Handler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": version,
	})
}
