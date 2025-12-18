package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Start(c *gin.Context) {
	code := c.GetHeader("code")

	if code == "" {
		c.HTML(http.StatusOK, "start.html", nil)
		return
	}
}
