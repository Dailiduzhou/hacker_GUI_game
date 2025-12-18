package router

import (
	"github.com/Dailiduzhou/hacker_GUI_game/client/controller"
	"github.com/gin-gonic/gin"
)

func RegisterRouters(r *gin.Engine) {
	r.GET("/init", controller.InitGame)
	r.GET("/api/v1/organization/code", controller.Start)
	r.POST("/requests/generate", controller.Request)
}
