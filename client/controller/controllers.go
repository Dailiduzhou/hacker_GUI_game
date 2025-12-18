package controller

import (
	"net/http"

	"github.com/Dailiduzhou/hacker_GUI_game/client/models"
	"github.com/Dailiduzhou/hacker_GUI_game/client/utils"
	"github.com/gin-gonic/gin"
)

var username string

func InitGame(c *gin.Context) {
	username = c.PostForm("name")
	if username == "" {
		c.JSON(http.StatusBadRequest, models.InternalResponse{
			Code: 400,
			Msg:  "用户名不能为空",
		})
		return
	}
	c.JSON(http.StatusOK, nil)
}

func Start(c *gin.Context) {
	code := c.Request.Header.Get("code")
	if code == "" {
		c.HTML(http.StatusOK, "start.html", nil)
		return
	}

	proxyReq, err := utils.NewRequest(utils.GETMETHOD,
		"http://localhost:8080/api/v1/organization/code",
		"",
		utils.DEFAULT,
		username,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "生成请求失败",
		})
		return
	}

	proxyResp, err := proxyReq.SendRequest()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "发送请求失败",
		})
		return
	}

	resp := proxyResp.FormatResp(http.StatusOK)
	c.JSON(http.StatusOK, resp)
}

func Request(c *gin.Context) {
	var req models.RequestGenrator
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "请求生成失败",
		})
		return
	}

	proxyReq, err := utils.NewRequest(req.Method,
		req.Url,
		req.Body,
		req.BodyType,
		username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "生成请求失败",
		})
		return
	}

	proxyResp, err := proxyReq.SendRequest()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "发送请求失败",
		})
		return
	}

	resp := proxyResp.FormatResp(http.StatusOK)
	c.JSON(http.StatusOK, resp)
}

func Base64Decode(c *gin.Context) {
	var req models.EncryptedBase64Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.InternalResponse{
			Code: 400,
			Msg:  "参数设定错误",
		})
		return
	}

	plaintext, err := utils.Base64Decode(req.Payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalResponse{
			Code: 500,
			Msg:  "Base64解密失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.InternalResponse{
		Code: 200,
		Msg:  "Base64解密成功",
		Data: plaintext,
	})
}

func Base64Encode(c *gin.Context) {

}
