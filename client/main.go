package main

import (
	"github.com/Dailiduzhou/hacker_GUI_game/client/router"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.LoadHTMLGlob("templates/*")

	router.RegisterRouters(r)
}
