package checkpoint1

import (
	"http-theft-bank/handler"
	"http-theft-bank/log"
	"http-theft-bank/pkg/constvar"
	"http-theft-bank/pkg/errno"
	"http-theft-bank/pkg/text"
	"http-theft-bank/pkg/token"
	"http-theft-bank/util"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CheckCode ... header的 code 生成token
// @Summary send user token
// @Description 站点1，返回token在头部
// @Tags organization
// @Accept  application/json
// @Produce  application/json
// @Param code header string true "代号名"
// @Success 200 {object} handler.Response
// @Failure 401 {object} handler.Response
// @Failure 500 {object} handler.Response
// @Router /organization/code [get]
func CheckCode(c *gin.Context) {
	log.Info("Message CheckCode function called.",
		zap.String("X-Request-Id", util.GetReqID(c)))

	code := c.Request.Header.Get("code")
	if code == "" {

		c.JSON(http.StatusOK, nil)
		return
	}

	Token, err := token.Sign(c, token.Context{Code: code}, "")

	if err != nil {
		log.Info("sign token wrong")
		handler.SendError(c, err, "try again", "sign token wrong")
		return
	}

	handler.SetResponseHeader(c, "passport", Token)
	handler.SetResponseHeader(c, constvar.FragmentField, constvar.Fragment1)

	handler.SendResponse(c, errno.OK, handler.TextInfo{
		Text: text.Text1Success,
	})
}
