package middleware

import (
	"hmi_plc_borrow_return_backend/utils"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TokenData struct {
	UserId   int
	Username string
	Password string
	Key      string
}

//生成token
func (token *TokenData) GenerateToken() string {
	return utils.Md5(token.Username + token.Password + token.Key)
}

func Jwt() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Println("jwt processing")
		token := c.GetHeader("Authorization")
		if token == "" {
			res := &utils.Response{
				Code: 1100,
				Msg:  "請求未攜帶token，無權限訪問",
			}
			res.Json(c)
			c.Abort()
			return
		}
		logrus.Debug("get Token:", token)

		data, found := utils.Cache.Get(token)
		if !found {
			res := &utils.Response{
				Code: 1100,
				Msg:  "token找不到或已過期",
			}
			res.Json(c)
			c.Abort()
			return
		}

		tokenData := data.(*TokenData)

		b := token != tokenData.GenerateToken()
		if b {
			res := &utils.Response{
				Code: 1100,
				Msg:  "token認證出錯",
			}
			res.Json(c)
			c.Abort()
			return
		}

		c.Set("token", data)
		//claims = c.MustGet("claims").(*CustomClaims)

		c.Next()
	}
}
