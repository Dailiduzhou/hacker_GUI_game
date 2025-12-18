package router

import (
	"github.com/Dailiduzhou/hacker_GUI_game/client/controller"
	"github.com/gin-gonic/gin"
)

func RegisterRouters(r *gin.Engine) {
	r.Any("/api/v1/organization/code", controller.Start)
}
