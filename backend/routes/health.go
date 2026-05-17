package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func Ready(c *gin.Context, drain *DrainController) {
	if drain != nil && drain.IsDraining() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"message": "draining"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
